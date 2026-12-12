package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type AuthHandler struct {
	Service       *services.AuthService
	Users         *services.UserService
	Settings      *services.SettingsService
	Categories    *services.CategoryService
	Expenses      *services.ExpenseService
	AI            *services.AIService
	AIParser      *services.AIParserService
	Reports       *services.ReportService
	Line          *services.LineService
	Plans         *services.PlanService
	Income        *services.IncomeService
	FrontendURL   string
	SecureCookies bool
}

const browserCookie = "myexpense_oauth_browser"
const refreshCookie = "myexpense_refresh"

func (h *AuthHandler) Register(e *echo.Echo) {
	group := e.Group("/api/v1")
	group.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store")
			c.Response().Header().Set("Referrer-Policy", "no-referrer")
			return next(c)
		}
	})
	limited := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{Rate: 1, Burst: 20, ExpiresIn: 3 * time.Minute}))
	group.GET("/auth/providers", h.providers)
	if h.Income != nil {
		group.GET("/incomes", h.incomeList, h.authenticated)
		group.GET("/incomes/:id", h.incomeGet, h.authenticated)
		group.POST("/incomes", h.incomeSave, h.origin, h.authenticated, limited)
		group.PATCH("/incomes/:id", h.incomeSave, h.origin, h.authenticated, limited)
		group.DELETE("/incomes/:id", h.incomeDelete, h.origin, h.authenticated, limited)
	}
	if h.Plans != nil {
		for path, kind := range map[string]string{"budgets": "budget", "recurring-expenses": "recurring"} {
			group.GET("/"+path, func(c echo.Context) error { return h.plansList(c, kind) }, h.authenticated)
			group.GET("/"+path+"/:id", func(c echo.Context) error { return h.plansGet(c, kind) }, h.authenticated)
			group.POST("/"+path, func(c echo.Context) error { return h.plansSave(c, kind) }, h.origin, h.authenticated, limited)
			group.PATCH("/"+path+"/:id", func(c echo.Context) error { return h.plansSave(c, kind) }, h.origin, h.authenticated, limited)
			group.DELETE("/"+path+"/:id", func(c echo.Context) error { return h.plansDelete(c, kind) }, h.origin, h.authenticated, limited)
			if kind == "budget" {
				group.GET("/"+path+"/:id/progress", func(c echo.Context) error { return h.plansGet(c, kind) }, h.authenticated)
			}
		}
	}
	if h.Line != nil {
		group.POST("/webhooks/line", h.lineWebhook)
		group.GET("/platform-accounts", h.platformAccounts, h.authenticated)
		group.GET("/platform-accounts/line/status", h.lineStatus, h.authenticated)
		group.DELETE("/platform-accounts/:id", h.lineUnlink, h.origin, h.authenticated, limited)
	}
	if h.Reports != nil {
		for _, period := range []string{"daily", "weekly", "monthly", "summary"} {
			group.GET("/reports/"+period, func(c echo.Context) error { return h.report(c, period) }, h.authenticated)
		}
	}
	if h.AIParser != nil {
		group.GET("/ai/drafts/:id", h.aiGetDraft, h.authenticated)
		parseLimited := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{Rate: 0.1, Burst: 3, ExpiresIn: 3 * time.Minute}))
		group.POST("/ai/parse", h.aiParse, h.origin, h.authenticated, parseLimited)
		group.POST("/ai/confirm", h.aiConfirm, h.origin, h.authenticated, limited)
	}
	if h.AI != nil {
		aiLimited := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{Rate: 1.0 / 30, Burst: 2, ExpiresIn: 3 * time.Minute}))
		group.GET("/ai/status", h.aiStatus, h.authenticated)
		group.POST("/ai/check", h.aiCheck, h.origin, h.authenticated, aiLimited)
	}
	group.GET("/auth/oauth/:provider/authorize", h.authorize, limited)
	group.GET("/auth/oauth/:provider/callback", h.callback, limited)
	group.POST("/auth/oauth/exchange", h.exchange, h.origin, limited)
	group.POST("/auth/refresh", h.refresh, h.origin, limited)
	group.POST("/auth/logout", h.logout, h.origin, limited)
	group.GET("/auth/me", h.me, h.authenticated)
	group.GET("/users/me", h.me, h.authenticated)
	if h.Settings != nil {
		group.GET("/settings", h.getSettings, h.authenticated)
		group.PATCH("/settings", h.updateSettings, h.origin, h.authenticated, limited)
	}
	if h.Users != nil {
		group.PATCH("/users/me", h.updateProfile, h.origin, h.authenticated, limited)
		group.DELETE("/users/me", h.requestDeletion, h.origin, h.authenticated, limited)
	}
	group.GET("/users/me/oauth-accounts", h.accounts, h.authenticated)
	if h.Expenses != nil {
		group.GET("/expenses", h.listExpenses, h.authenticated)
		group.GET("/expenses/:id", h.getExpense, h.authenticated)
		group.POST("/expenses", h.saveExpense, h.origin, h.authenticated, limited)
		group.PATCH("/expenses/:id", h.saveExpense, h.origin, h.authenticated, limited)
		group.DELETE("/expenses", h.deleteExpenses, h.origin, h.authenticated, limited)
		group.DELETE("/expenses/:id", h.deleteExpense, h.origin, h.authenticated, limited)
	}
	if h.Categories != nil {
		group.GET("/categories", h.listCategories, h.authenticated)
		group.GET("/categories/:id", h.getCategory, h.authenticated)
		group.POST("/categories", h.saveCategory, h.origin, h.authenticated, limited)
		group.PATCH("/categories/:id", h.saveCategory, h.origin, h.authenticated, limited)
		group.DELETE("/categories/:id", h.deleteCategory, h.origin, h.authenticated, limited)
	}
	group.POST("/users/me/oauth-accounts/:provider/authorize", h.link, h.origin, h.authenticated, limited)
	group.DELETE("/users/me/oauth-accounts/:provider", h.unlink, h.origin, h.authenticated, limited)
}

func (h *AuthHandler) origin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if c.Request().Header.Get("Origin") != h.FrontendURL {
			return echo.NewHTTPError(http.StatusForbidden)
		}
		return next(c)
	}
}
func (h *AuthHandler) authenticated(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return h.failure(c, models.ErrUnauthorized)
		}
		access, err := h.Service.Authenticate(c.Request().Context(), strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			return h.failure(c, err)
		}
		c.Set("auth", access)
		return next(c)
	}
}
func (h *AuthHandler) failure(c echo.Context, err error) error {
	code, message, tag := http.StatusServiceUnavailable, "Sign-in is temporarily unavailable. Please try again.", "AUTH_UNAVAILABLE"
	switch {
	case errors.Is(err, models.ErrUnauthorized):
		code, message, tag = http.StatusUnauthorized, "Your sign-in has expired or could not be verified. Please sign in again.", "INVALID_SESSION"
	case errors.Is(err, models.ErrConflict):
		code, message, tag = http.StatusConflict, "This sign-in identity is already linked to an account.", "IDENTITY_CONFLICT"
	case errors.Is(err, models.ErrLastProvider):
		code, message, tag = http.StatusConflict, "Keep at least one sign-in method linked.", "LAST_PROVIDER"
	case errors.Is(err, models.ErrProviderUnavailable):
		code, message, tag = http.StatusServiceUnavailable, "This sign-in provider has not been configured.", "PROVIDER_UNAVAILABLE"
	}
	return c.JSON(code, Response{Success: false, Message: message, Errors: []map[string]string{{"code": tag, "message": message}}})
}
func cookieValue(c echo.Context, name string) string {
	cookie, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}
func (h *AuthHandler) setCookie(c echo.Context, name, value string, lifetime time.Duration) {
	c.SetCookie(&http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: h.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: int(lifetime.Seconds()), Expires: time.Now().Add(lifetime)})
}
func (h *AuthHandler) clearRefresh(c echo.Context) {
	c.SetCookie(&http.Cookie{Name: refreshCookie, Path: "/", HttpOnly: true, Secure: h.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0)})
}
func (h *AuthHandler) browser(c echo.Context) string {
	value := cookieValue(c, browserCookie)
	if len(value) != 43 {
		value = services.RandomToken()
	}
	h.setCookie(c, browserCookie, value, services.TransactionLifetime)
	return value
}
func (h *AuthHandler) providers(c echo.Context) error {
	_, google := h.Service.Providers["google"]
	_, line := h.Service.Providers["line"]
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Available sign-in providers", Data: map[string]bool{"google": google, "line": line}})
}
func (h *AuthHandler) authorize(c echo.Context) error {
	destination, err := h.Service.Begin(c.Request().Context(), c.Param("provider"), h.browser(c), models.AccessSession{})
	if err != nil {
		return c.Redirect(http.StatusSeeOther, h.FrontendURL+"/login#error=provider_unavailable")
	}
	return c.Redirect(http.StatusFound, destination)
}
func (h *AuthHandler) callback(c echo.Context) error {
	if c.QueryParam("error") != "" {
		return c.Redirect(http.StatusSeeOther, h.FrontendURL+"/login#error=access_denied")
	}
	grant, err := h.Service.Callback(c.Request().Context(), c.Param("provider"), c.QueryParam("state"), c.QueryParam("code"), cookieValue(c, browserCookie))
	if err != nil {
		reason := "sign_in_failed"
		if errors.Is(err, models.ErrConflict) {
			reason = "identity_conflict"
		}
		return c.Redirect(http.StatusSeeOther, h.FrontendURL+"/login#error="+reason)
	}
	// A short-lived application code goes in the fragment, never provider tokens.
	return c.Redirect(http.StatusSeeOther, h.FrontendURL+"/auth/callback#code="+grant)
}
func (h *AuthHandler) exchange(c echo.Context) error {
	var input struct {
		Code string `json:"code"`
	}
	if err := c.Bind(&input); err != nil || len(input.Code) != 43 {
		return h.failure(c, models.ErrUnauthorized)
	}
	result, err := h.Service.Exchange(c.Request().Context(), input.Code, cookieValue(c, browserCookie))
	if err != nil {
		return h.failure(c, err)
	}
	h.setCookie(c, refreshCookie, result.RefreshToken, services.RefreshLifetime)
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Signed in", Data: result})
}
func (h *AuthHandler) refresh(c echo.Context) error {
	result, err := h.Service.Refresh(c.Request().Context(), cookieValue(c, refreshCookie))
	if err != nil {
		if errors.Is(err, models.ErrUnauthorized) {
			h.clearRefresh(c)
		}
		return h.failure(c, err)
	}
	h.setCookie(c, refreshCookie, result.RefreshToken, services.RefreshLifetime)
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Session refreshed", Data: result})
}
func (h *AuthHandler) logout(c echo.Context) error {
	err := h.Service.Logout(c.Request().Context(), cookieValue(c, refreshCookie))
	if err != nil {
		return h.failure(c, err)
	}
	h.clearRefresh(c)
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Signed out"})
}
func (h *AuthHandler) me(c echo.Context) error {
	access := c.Get("auth").(models.AccessSession)
	user, err := h.Service.Repo.User(c.Request().Context(), access.UserID)
	if err != nil {
		return h.failure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Current user", Data: user})
}
func (h *AuthHandler) accounts(c echo.Context) error {
	accounts, err := h.Service.Repo.Accounts(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID)
	if err != nil {
		return h.failure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Linked sign-in accounts", Data: accounts})
}
func (h *AuthHandler) link(c echo.Context) error {
	destination, err := h.Service.Begin(c.Request().Context(), c.Param("provider"), h.browser(c), c.Get("auth").(models.AccessSession))
	if err != nil {
		return h.failure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Continue with provider", Data: map[string]string{"authorize_url": destination}})
}
func (h *AuthHandler) unlink(c echo.Context) error {
	provider := c.Param("provider")
	if provider != "google" && provider != "line" {
		return echo.NewHTTPError(http.StatusNotFound)
	}
	if err := h.Service.Repo.Unlink(c.Request().Context(), c.Get("auth").(models.AccessSession).UserID, provider); err != nil {
		return h.failure(c, err)
	}
	return c.JSON(http.StatusOK, Response{Success: true, Message: "Sign-in provider unlinked"})
}
