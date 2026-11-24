package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"myexpense/backend/internal/models"
	"regexp"
	"strings"
	"time"
)

type LineRepository interface {
	Accounts(context.Context, string) ([]models.PlatformAccount, error)
	IssueCode(context.Context, string, string) (time.Time, error)
	CodeStatus(context.Context, string, string) (*models.PlatformAccount, error)
	Link(context.Context, string, string) (models.PlatformAccount, error)
	Unlink(context.Context, string, string) error
	Resolve(context.Context, string) (models.PlatformAccount, error)
	Enqueue(context.Context, []models.LineEvent) error
	Claim(context.Context, bool) (models.LineJob, models.LineOutbox, error)
	Bind(context.Context, models.LineJob, models.PlatformAccount) error
	AttachDraft(context.Context, models.LineJob, string) error
	Complete(context.Context, models.LineJob, *models.LineDelivery) error
	Retry(context.Context, string, string, bool, string, bool) error
	Delivered(context.Context, models.LineOutbox) error
	Action(context.Context, string, string) (models.LineAction, models.PlatformAccount, error)
	Rate(context.Context, string, string, int) (int, error)
}
type LineMessenger interface {
	Push(context.Context, string, string, json.RawMessage) error
}
type LineService struct {
	ConversationEnabled          bool
	ConversationProvider         Provider
	ConversationJSON             bool
	Reports                      *ReportService
	Plans                        *PlanService
	Categories                   *CategoryService
	Expenses                     *ExpenseService
	Income                       *IncomeService
	Repo                         LineRepository
	Messenger                    LineMessenger
	Parser                       *AIParserService
	Settings                     *SettingsService
	Secret, FrontendURL, BasicID string
	Enabled                      bool
}

var lineSubject = regexp.MustCompile(`^U[0-9a-fA-F]{32}$`)
var lineCode = regexp.MustCompile(`^[A-Z2-7]{10}$`)

func (s *LineService) Signature(body []byte, signature string) bool {
	decoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || len(decoded) != sha256.Size || s.Secret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(s.Secret))
	mac.Write(body)
	return hmac.Equal(decoded, mac.Sum(nil))
}
func (s *LineService) Receive(ctx context.Context, body []byte, signature string) error {
	if !s.Enabled {
		return models.ErrLineUnavailable
	}
	if !s.Signature(body, signature) {
		return models.ErrUnauthorized
	}
	var input struct {
		Events []models.LineEvent `json:"events"`
	}
	if json.Unmarshal(body, &input) != nil || input.Events == nil || len(input.Events) > 100 {
		return expenseValidation("body", "INVALID_WEBHOOK", "Invalid LINE webhook body.")
	}
	for _, event := range input.Events {
		if event.ID == "" || len(event.ID) > 128 || len(event.Type) > 64 || len(event.Message.Text) > 32*1024 || len(event.Postback.Data) > 512 {
			return expenseValidation("event", "INVALID_EVENT", "Invalid LINE webhook event.")
		}
	}
	return s.Repo.Enqueue(ctx, input.Events)
}
func (s *LineService) GenerateCode(ctx context.Context, owner string) (models.LineLinkCode, error) {
	if owner == "" {
		return models.LineLinkCode{}, models.ErrUnauthorized
	}
	if !s.Enabled {
		return models.LineLinkCode{}, models.ErrLineUnavailable
	}
	var random [10]byte
	if _, err := rand.Read(random[:]); err != nil {
		return models.LineLinkCode{}, err
	}
	code := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(random[:])[:10]
	expires, err := s.Repo.IssueCode(ctx, owner, TokenHash("line-link:"+code))
	return models.LineLinkCode{Code: code, ExpiresAt: expires, ExpiresIn: 300}, err
}
func (s *LineService) LinkStatus(ctx context.Context, owner, code string) (*models.PlatformAccount, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if owner == "" {
		return nil, models.ErrUnauthorized
	}
	if !lineCode.MatchString(code) {
		return nil, models.ErrLineCode
	}
	return s.Repo.CodeStatus(ctx, owner, TokenHash("line-link:"+code))
}
func (s *LineService) RunInbox(ctx context.Context) {
	var lastCleanup time.Time
	for ctx.Err() == nil {
		if time.Since(lastCleanup) > time.Minute {
			if repo, ok := s.Repo.(interface{ Maintain(context.Context) error }); ok {
				repo.Maintain(ctx)
			}
			lastCleanup = time.Now()
		}
		job, _, err := s.Repo.Claim(ctx, false)
		if err != nil {
			if !linePause(ctx, time.Second) {
				return
			}
			continue
		}
		work, cancel := context.WithTimeout(ctx, 140*time.Second)
		err = s.ProcessJob(work, job)
		cancel()
		if err != nil {
			s.Repo.Retry(ctx, job.ID, job.Lease, false, "PROCESSING_FAILED", job.Attempts < 3)
		}
	}
}
func (s *LineService) RunOutbox(ctx context.Context) {
	for ctx.Err() == nil {
		_, out, err := s.Repo.Claim(ctx, true)
		if err != nil {
			if !linePause(ctx, time.Second) {
				return
			}
			continue
		}
		if out.AccountID != "" {
			account, err := s.Repo.Resolve(ctx, out.Subject)
			if err != nil || account.ID != out.AccountID {
				s.Repo.Retry(ctx, out.ID, out.Lease, true, "ACCOUNT_UNLINKED", false)
				continue
			}
		}
		err = s.Messenger.Push(ctx, out.Subject, out.ID, out.Messages)
		if err == nil {
			s.Repo.Delivered(ctx, out)
		} else {
			s.Repo.Retry(ctx, out.ID, out.Lease, true, "DELIVERY_FAILED", out.Attempts < 5 && !errors.Is(err, models.ErrLineDeliveryPermanent))
		}
	}
}
func linePause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
