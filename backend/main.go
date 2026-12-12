package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"

	"myexpense/backend/internal/config"
	"myexpense/backend/internal/database"
	"myexpense/backend/internal/handlers"
	"myexpense/backend/internal/repositories"
	"myexpense/backend/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration invalid", "error", err)
		os.Exit(1)
	}
	e := handlers.New(cfg.Name, cfg.FrontendURL)
	startup, startupCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer startupCancel()
	pool, err := database.OpenPostgres(startup, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed")
		os.Exit(1)
	}
	defer pool.Close()
	cache, err := database.OpenRedis(startup, cfg.RedisURL)
	if err != nil {
		slog.Error("cache connection failed")
		os.Exit(1)
	}
	defer cache.Close()
	providers := map[string]services.IdentityProvider{}
	for name, settings := range cfg.OAuth {
		provider, err := repositories.NewOAuthProvider(name, settings, cfg.LineEmailScope)
		if err != nil {
			slog.Error("OAuth provider setup failed", "provider", name)
			os.Exit(1)
		}
		providers[name] = provider
	}
	auth := &services.AuthService{Repo: &repositories.AuthRepository{Pool: pool}, Store: &repositories.AuthStore{Client: cache}, Providers: providers}
	users := &services.UserService{Repo: &repositories.UserRepository{Pool: pool}}
	settings := &services.SettingsService{Repo: &repositories.SettingsRepository{Pool: pool}}
	categories := &services.CategoryService{Repo: &repositories.CategoryRepository{Pool: pool}}
	expenses := &services.ExpenseService{Repo: &repositories.ExpenseRepository{Pool: pool}, Settings: settings}
	ai := &services.AIService{ProviderName: cfg.AI.Provider, Model: cfg.AI.Model}
	if cfg.AI.Configured() {
		provider, err := repositories.NewCompatibleAIProvider(cfg.AI, nil)
		if err != nil {
			slog.Error("AI provider setup failed")
			os.Exit(1)
		}
		ai.Provider = provider
	}
	parser := &services.AIParserService{Provider: ai.Provider, Drafts: &repositories.AIDraftRepository{Pool: pool}, Settings: settings, Categories: categories, Expenses: expenses, JSONOutput: !cfg.AI.EnableThinking}
	plans := &services.PlanService{Repo: &repositories.PlanRepository{Pool: pool}, Expenses: expenses, Settings: settings}
	reports := &services.ReportService{Repo: &repositories.ReportRepository{Pool: pool}, Settings: settings, Rates: &repositories.ExchangeRates{Pool:pool}}
	income := &services.IncomeService{Repo: &repositories.IncomeRepository{Pool: pool}, Expenses: expenses, Settings: settings, Provider: ai.Provider, JSONOutput: !cfg.AI.EnableThinking}
	line := &services.LineService{ConversationEnabled: true, ConversationProvider: ai.Provider, ConversationJSON: !cfg.AI.EnableThinking, Reports: reports, Plans: plans, Categories: categories, Expenses: expenses, Income: income, Repo: &repositories.LineRepository{Pool: pool}, Messenger: repositories.NewLineClient(cfg.LineMessaging.AccessToken, nil), Parser: parser, Settings: settings, Secret: cfg.LineMessaging.Secret, BasicID: cfg.LineMessaging.BasicID, FrontendURL: cfg.FrontendURL, Enabled: cfg.LineMessaging.Configured()}
	(&handlers.AuthHandler{Service: auth, Users: users, Settings: settings, Categories: categories, Expenses: expenses, AI: ai, AIParser: parser, Reports: reports, Plans: plans, Income: income, Line: line, FrontendURL: cfg.FrontendURL, SecureCookies: cfg.SecureCookies}).Register(e)
	// Avoid trusting spoofed forwarding headers for authentication rate limits.
	e.IPExtractor = echo.ExtractIPDirect()
	e.Server.ReadHeaderTimeout = 5 * time.Second
	e.Server.ReadTimeout = 15 * time.Second
	e.Server.WriteTimeout = max(45*time.Second, cfg.AI.Timeout+10*time.Second)
	e.Server.IdleTimeout = 60 * time.Second
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go plans.Run(ctx)
	if line.Enabled {
		go line.RunInbox(ctx)
		go line.RunOutbox(ctx)
	}
	done := make(chan error, 1)
	go func() { done <- e.Start(":" + cfg.Port) }()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := e.Shutdown(shutdown); err != nil {
			slog.Error("shutdown failed", "error", err)
			os.Exit(1)
		}
	}
}
