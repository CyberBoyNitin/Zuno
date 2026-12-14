package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/auth"
	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/config"
	"github.com/CyberBoyNitin/Zuno/apps/gateway/internal/store"
)

func testConfig() *config.Config {
	return &config.Config{
		CORSOrigin:             "http://localhost:3000",
		EncryptionKey:          []byte("0123456789abcdef0123456789abcdef"),
		SignupEnabled:          true,
		SignupRateLimitPerHour: 100,
		LoginRateLimitPerMin:   100,
		FreeRateLimitOrgPerMin: 120,
		FreeRateLimitKeyPerMin: 60,
		FreeRateLimitIPPerMin:  60,
		MaxAPIKeysPerOrg:       5,
	}
}

func requestJSON(h http.Handler, method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func postJSON(h http.Handler, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	return requestJSON(h, http.MethodPost, path, body, cookie)
}

func putJSON(h http.Handler, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	return requestJSON(h, http.MethodPut, path, body, cookie)
}

type signupResponse struct {
	User struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
	Organization struct {
		ID string `json:"id"`
	} `json:"organization"`
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "zuno_session" {
			return c
		}
	}
	return nil
}

func TestSignupCanBeDisabled(t *testing.T) {
	cfg := testConfig()
	cfg.SignupEnabled = false
	srv := New(cfg, store.NewMemory())

	rec := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "user@example.com", "password": "password123",
	}, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSignupNormalizesEmailAndUsesFreeLimits(t *testing.T) {
	cfg := testConfig()
	cfg.FreeRateLimitOrgPerMin = 7
	cfg.FreeRateLimitKeyPerMin = 8
	cfg.FreeRateLimitIPPerMin = 9
	st := store.NewMemory()
	srv := New(cfg, st)

	rec := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "User@Example.COM", "password": "password123", "org_name": "Acme",
	}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var out signupResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.User.Email != "user@example.com" {
		t.Fatalf("email was not normalized: %q", out.User.Email)
	}
	p, err := st.GetRoutingPolicy(out.Organization.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p.RateLimitOrgPerMin != 7 || p.RateLimitKeyPerMin != 8 || p.RateLimitIPPerMin != 9 {
		t.Fatalf("free limits not applied: %+v", p)
	}
}

func TestSignupIsCaseInsensitiveForExistingEmail(t *testing.T) {
	cfg := testConfig()
	st := store.NewMemory()
	srv := New(cfg, st)

	first := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "User@Example.com", "password": "password123",
	}, nil)
	if first.Code != http.StatusCreated {
		t.Fatalf("first signup: expected 201, got %d: %s", first.Code, first.Body.String())
	}
	second := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "user@example.COM", "password": "password123",
	}, nil)
	if second.Code != http.StatusConflict {
		t.Fatalf("second signup: expected 409, got %d: %s", second.Code, second.Body.String())
	}
}

func TestSignupRateLimit(t *testing.T) {
	cfg := testConfig()
	cfg.SignupRateLimitPerHour = 1
	srv := New(cfg, store.NewMemory())

	first := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "one@example.com", "password": "password123",
	}, nil)
	if first.Code != http.StatusCreated {
		t.Fatalf("first signup: expected 201, got %d: %s", first.Code, first.Body.String())
	}
	second := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "two@example.com", "password": "password123",
	}, nil)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second signup: expected 429, got %d: %s", second.Code, second.Body.String())
	}
	if second.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}

func TestLoginRateLimitAndEmailNormalization(t *testing.T) {
	cfg := testConfig()
	cfg.LoginRateLimitPerMin = 1
	st := store.NewMemory()
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	u, err := st.CreateUser("login@example.com", hash)
	if err != nil {
		t.Fatal(err)
	}
	org, err := st.CreateOrganization("Acme", "acme")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddMembership(org.ID, u.ID, "admin"); err != nil {
		t.Fatal(err)
	}
	srv := New(cfg, st)

	first := postJSON(srv.Handler(), "/api/auth/login", map[string]string{
		"email": "LOGIN@Example.COM", "password": "password123",
	}, nil)
	if first.Code != http.StatusOK {
		t.Fatalf("first login: expected 200, got %d: %s", first.Code, first.Body.String())
	}
	second := postJSON(srv.Handler(), "/api/auth/login", map[string]string{
		"email": "login@example.com", "password": "password123",
	}, nil)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second login: expected 429, got %d: %s", second.Code, second.Body.String())
	}
}

func TestAPIKeyLimit(t *testing.T) {
	cfg := testConfig()
	cfg.MaxAPIKeysPerOrg = 1
	srv := New(cfg, store.NewMemory())

	signup := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "keys@example.com", "password": "password123",
	}, nil)
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup: expected 201, got %d: %s", signup.Code, signup.Body.String())
	}
	cookie := sessionCookie(signup)
	if cookie == nil {
		t.Fatal("signup did not set a session cookie")
	}
	first := postJSON(srv.Handler(), "/api/keys", map[string]string{"name": "first"}, cookie)
	if first.Code != http.StatusCreated {
		t.Fatalf("first key: expected 201, got %d: %s", first.Code, first.Body.String())
	}
	second := postJSON(srv.Handler(), "/api/keys", map[string]string{"name": "second"}, cookie)
	if second.Code != http.StatusForbidden {
		t.Fatalf("second key: expected 403, got %d: %s", second.Code, second.Body.String())
	}
}

func TestOnboardingUsesPublicAppURL(t *testing.T) {
	cfg := testConfig()
	cfg.PublicAppURL = "https://zuno.example"
	srv := New(cfg, store.NewMemory())

	signup := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "onboarding@example.com", "password": "password123",
	}, nil)
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup: expected 201, got %d: %s", signup.Code, signup.Body.String())
	}
	cookie := sessionCookie(signup)
	req := httptest.NewRequest(http.MethodGet, "/api/onboarding", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("onboarding: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Endpoint string `json:"endpoint"`
		Curl     string `json:"curl"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Endpoint != "https://zuno.example/v1" {
		t.Fatalf("unexpected endpoint: %q", out.Endpoint)
	}
	if !strings.Contains(out.Curl, "https://zuno.example/v1/chat/completions") {
		t.Fatalf("curl does not use public URL: %q", out.Curl)
	}
}

func TestSignupValidatesOrgNameBeforeCreatingUser(t *testing.T) {
	cfg := testConfig()
	st := store.NewMemory()
	srv := New(cfg, st)

	rec := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "longorg@example.com", "password": "password123",
		"org_name": strings.Repeat("a", 81),
	}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := st.GetUserByEmail("longorg@example.com"); err == nil {
		t.Fatal("user was created despite invalid organization name")
	}
}

func TestSaaSSettingsCannotRaiseRateLimits(t *testing.T) {
	cfg := testConfig()
	cfg.SaaSMode = true
	cfg.FreeRateLimitOrgPerMin = 7
	cfg.FreeRateLimitKeyPerMin = 8
	cfg.FreeRateLimitIPPerMin = 9
	srv := New(cfg, store.NewMemory())

	signup := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "settings@example.com", "password": "password123",
	}, nil)
	cookie := sessionCookie(signup)
	if cookie == nil {
		t.Fatal("signup did not set a session cookie")
	}
	rec := putJSON(srv.Handler(), "/api/settings", map[string]any{
		"routing_policy": map[string]any{
			"optimization_mode":      "SHADOW",
			"default_model":          "mock-medium",
			"semantic_cache_enabled": true,
			"cache_ttl_seconds":      999999,
			"rate_limit_org_per_min": 999999,
			"rate_limit_key_per_min": 999999,
			"rate_limit_ip_per_min":  999999,
		},
	}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("settings: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		RoutingPolicy struct {
			CacheTTLSeconds    int `json:"cache_ttl_seconds"`
			RateLimitOrgPerMin int `json:"rate_limit_org_per_min"`
			RateLimitKeyPerMin int `json:"rate_limit_key_per_min"`
			RateLimitIPPerMin  int `json:"rate_limit_ip_per_min"`
		} `json:"routing_policy"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.RoutingPolicy.RateLimitOrgPerMin != 7 || out.RoutingPolicy.RateLimitKeyPerMin != 8 || out.RoutingPolicy.RateLimitIPPerMin != 9 {
		t.Fatalf("hosted rate limits were not enforced: %+v", out.RoutingPolicy)
	}
	if out.RoutingPolicy.CacheTTLSeconds != config.MaxHostedCacheTTLSeconds {
		t.Fatalf("cache TTL was not capped: %d", out.RoutingPolicy.CacheTTLSeconds)
	}
}

func TestSaaSRoutingCannotRaiseRateLimits(t *testing.T) {
	cfg := testConfig()
	cfg.SaaSMode = true
	cfg.FreeRateLimitOrgPerMin = 7
	cfg.FreeRateLimitKeyPerMin = 8
	cfg.FreeRateLimitIPPerMin = 9
	srv := New(cfg, store.NewMemory())

	signup := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "routing@example.com", "password": "password123",
	}, nil)
	cookie := sessionCookie(signup)
	if cookie == nil {
		t.Fatal("signup did not set a session cookie")
	}
	rec := putJSON(srv.Handler(), "/api/routing", map[string]any{
		"optimization_mode":      "SHADOW",
		"default_model":          "mock-medium",
		"cache_ttl_seconds":      999999,
		"rate_limit_org_per_min": 999999,
		"rate_limit_key_per_min": 999999,
		"rate_limit_ip_per_min":  999999,
	}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("routing: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		CacheTTLSeconds    int `json:"cache_ttl_seconds"`
		RateLimitOrgPerMin int `json:"rate_limit_org_per_min"`
		RateLimitKeyPerMin int `json:"rate_limit_key_per_min"`
		RateLimitIPPerMin  int `json:"rate_limit_ip_per_min"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.RateLimitOrgPerMin != 7 || out.RateLimitKeyPerMin != 8 || out.RateLimitIPPerMin != 9 {
		t.Fatalf("hosted rate limits were not enforced: %+v", out)
	}
	if out.CacheTTLSeconds != config.MaxHostedCacheTTLSeconds {
		t.Fatalf("cache TTL was not capped: %d", out.CacheTTLSeconds)
	}
}

func TestSaaSRejectsCustomProviderBaseURL(t *testing.T) {
	cfg := testConfig()
	cfg.SaaSMode = true
	srv := New(cfg, store.NewMemory())

	signup := postJSON(srv.Handler(), "/api/auth/signup", map[string]string{
		"email": "provider@example.com", "password": "password123",
	}, nil)
	cookie := sessionCookie(signup)
	if cookie == nil {
		t.Fatal("signup did not set a session cookie")
	}
	bad := postJSON(srv.Handler(), "/api/providers", map[string]string{
		"provider": "openai", "base_url": "http://169.254.169.254/latest/meta-data", "api_key": "sk-test",
	}, cookie)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("custom base URL: expected 400, got %d: %s", bad.Code, bad.Body.String())
	}
	good := postJSON(srv.Handler(), "/api/providers", map[string]string{
		"provider": "openai", "base_url": "", "api_key": "sk-test",
	}, cookie)
	if good.Code != http.StatusCreated {
		t.Fatalf("platform endpoint: expected 201, got %d: %s", good.Code, good.Body.String())
	}
}
