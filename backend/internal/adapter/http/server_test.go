package httpadapter

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kkib/backend/internal/config"
	"kkib/backend/internal/domain/shared"
)

func newTestServer() http.Handler {
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		AppEnv:       "test",
		PublicOrigin: "http://127.0.0.1:5173",
	}
	return New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil).Handler()
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status = %q, want ok", body["status"])
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("X-Frame-Options = %q", rec.Header().Get("X-Frame-Options"))
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("Content-Security-Policy = %q", rec.Header().Get("Content-Security-Policy"))
	}
	if !strings.Contains(rec.Header().Get("X-Robots-Tag"), "noarchive") {
		t.Fatalf("X-Robots-Tag = %q", rec.Header().Get("X-Robots-Tag"))
	}
}

func TestRecoveryReturnsGenericError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := withSecurityHeaders(withRecovery(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("sensitive internal detail")
	})))
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "sensitive internal detail") {
		t.Fatalf("body leaked panic detail: %s", rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
}

func TestHealthRejectsPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/health", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestCrawlersAndArchiversAreRejected(t *testing.T) {
	userAgents := []string{
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
		"ia_archiver",
		"Mozilla/5.0 (compatible; archive.org_bot +http://archive.org/details/archive.org_bot)",
		"CCBot/2.0",
		"GPTBot/1.0",
		"HTTrack 3.0",
	}
	for _, userAgent := range userAgents {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Header.Set("User-Agent", userAgent)
		rec := httptest.NewRecorder()
		newTestServer().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("UA %q status = %d, want 403", userAgent, rec.Code)
		}
		if header := rec.Header().Get("X-Robots-Tag"); !strings.Contains(header, "noindex") || !strings.Contains(header, "noarchive") {
			t.Fatalf("UA %q X-Robots-Tag = %q", userAgent, header)
		}
	}
}

func TestCrawlersAreRejectedButBrowserAndHealthClientAreAllowed(t *testing.T) {
	for _, userAgent := range []string{
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/130.0 Safari/537.36",
		"Wget/1.21.4",
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Header.Set("User-Agent", userAgent)
		rec := httptest.NewRecorder()
		newTestServer().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("UA %q status = %d, want 200", userAgent, rec.Code)
		}
	}
}

func TestRobotsTxtDisallowsAllAndIsReadableByCrawlers(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	req.Header.Set("User-Agent", "Googlebot/2.1")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Disallow: /") {
		t.Fatalf("robots.txt body = %q", rec.Body.String())
	}
}

func TestDecodeStrictJSONRejectsUnknownField(t *testing.T) {
	type payload struct {
		Title string `json:"title"`
	}
	var target payload
	err := DecodeStrictJSON(strings.NewReader(`{"title":"食費","extra":"x"}`), &target)
	if err == nil {
		t.Fatal("DecodeStrictJSON() error = nil, want error")
	}
}

func TestWriteServiceErrorMapsValidationAndHidesInternalDetails(t *testing.T) {
	server := &Server{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	validationRec := httptest.NewRecorder()
	server.writeServiceError(validationRec, &shared.ValidationError{Field: "id", Rule: "invalid"})
	if validationRec.Code != http.StatusBadRequest {
		t.Fatalf("validation status = %d, want 400", validationRec.Code)
	}
	var validationBody struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(validationRec.Body.Bytes(), &validationBody); err != nil {
		t.Fatalf("unmarshal validation: %v", err)
	}
	if validationBody.Error.Code != "validation_failed" || validationBody.Error.Fields["id"] != "invalid" {
		t.Fatalf("validation body = %+v", validationBody)
	}
	internalRec := httptest.NewRecorder()
	server.writeServiceError(internalRec, errors.New("pq: relation users password_hash detail"))
	if internalRec.Code != http.StatusInternalServerError {
		t.Fatalf("internal status = %d, want 500", internalRec.Code)
	}
	if strings.Contains(internalRec.Body.String(), "pq:") || strings.Contains(internalRec.Body.String(), "password_hash") {
		t.Fatalf("internal body leaked detail: %s", internalRec.Body.String())
	}
}

func TestDecodeStrictJSONRejectsTrailingDataAndOversizeBody(t *testing.T) {
	type payload struct {
		Title string `json:"title"`
	}
	var target payload
	if err := DecodeStrictJSON(strings.NewReader(`{"title":"食費"}{"title":"外食"}`), &target); err == nil {
		t.Fatal("trailing JSON error = nil, want error")
	}
	huge := `{"title":"` + strings.Repeat("a", maxJSONBodyBytes) + `"}`
	if err := DecodeStrictJSON(strings.NewReader(huge), &target); err == nil {
		t.Fatal("oversize body error = nil, want error")
	}
	if err := DecodeStrictJSON(strings.NewReader(`{"title":"食費"}`), &target); err != nil {
		t.Fatalf("valid body error = %v", err)
	}
	if target.Title != "食費" {
		t.Fatalf("target.Title = %q", target.Title)
	}
}
