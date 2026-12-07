// Unit tests for the audit and log-analyzer domain rules that
// need no database: redaction, CSV rendering, saved-search and
// export-filter validation, pagination, and the 503 behavior of
// the module with no database configured (ADR-013).
package loganalyzer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRedactText(t *testing.T) {
	secret := "hunter2-secret-value"
	in := "login failed for user bob password=" + secret + " token=abc123"
	out := redactText(in)
	if strings.Contains(out, secret) || strings.Contains(out, "abc123") {
		t.Fatalf("redactText kept a secret value: %q", out)
	}
	if !strings.Contains(out, redactMarker) {
		t.Fatalf("redactText did not mark the redaction: %q", out)
	}
	if !strings.Contains(out, "login failed for user bob") {
		t.Fatalf("redactText dropped benign text: %q", out)
	}
	if got := redactText("plain message, nothing secret"); got != "plain message, nothing secret" {
		t.Fatalf("redactText changed benign text: %q", got)
	}
}

func TestRedactDetails(t *testing.T) {
	details := map[string]any{
		"invoice_id": "inv-1",
		"api_key":    "sk-live-SECRET-VALUE-123",
		"nested":     map[string]any{"password": "p4ss-secret", "ok": "kept"},
		"note":       "token=tok-secret-value inside text",
	}
	out := redactDetails(details)
	if out["invoice_id"] != "inv-1" {
		t.Fatalf("redactDetails dropped a benign value: %+v", out)
	}
	if out["api_key"] != redactMarker {
		t.Fatalf("redactDetails did not redact api_key: %+v", out)
	}
	nested, ok := out["nested"].(map[string]any)
	if !ok || nested["password"] != redactMarker || nested["ok"] != "kept" {
		t.Fatalf("redactDetails nested redaction wrong: %+v", out)
	}
	if strings.Contains(out["note"].(string), "tok-secret-value") {
		t.Fatalf("redactDetails did not redact text assignment: %+v", out)
	}
	if redactDetails(nil) != nil {
		t.Fatal("redactDetails(nil) is not nil")
	}
}

func TestAuditEventCSVRedactsSecrets(t *testing.T) {
	actor := "actor-1"
	events := []AuditEvent{{
		ID: "11111111-1111-1111-1111-111111111111", TenantID: "22222222-2222-2222-2222-222222222222",
		Domain: "finance", Action: "finance.payment.recorded", ActorID: &actor,
		ActorType: "user", Details: map[string]any{"api_key": "sk-live-SECRET-VALUE-123"},
		OccurredAt: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
	}}
	data, err := auditEventCSV(events)
	if err != nil {
		t.Fatalf("auditEventCSV: %v", err)
	}
	csvText := string(data)
	if !strings.HasPrefix(csvText, "id,tenant_id,domain,action,") {
		t.Fatalf("audit CSV header wrong: %q", csvText)
	}
	if strings.Contains(csvText, "sk-live-SECRET-VALUE-123") {
		t.Fatalf("audit CSV leaks a secret value: %q", csvText)
	}
	if !strings.Contains(csvText, redactMarker) || !strings.Contains(csvText, "finance.payment.recorded") {
		t.Fatalf("audit CSV missing redaction marker or row: %q", csvText)
	}
}

func TestAppLogCSVRedactsSecrets(t *testing.T) {
	entries := []AppLogEntry{{
		ID: "11111111-1111-1111-1111-111111111111", Module: "finance",
		Operation: "finance.payment.recorded", Severity: "error",
		Message:       "payment failed password=hunter2-secret-value",
		CorrelationID: "corr-1", OccurredAt: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
	}}
	data, err := appLogCSV(entries)
	if err != nil {
		t.Fatalf("appLogCSV: %v", err)
	}
	csvText := string(data)
	if strings.Contains(csvText, "hunter2-secret-value") {
		t.Fatalf("log CSV leaks a secret value: %q", csvText)
	}
	if !strings.Contains(csvText, redactMarker) || !strings.Contains(csvText, "payment failed") {
		t.Fatalf("log CSV missing redaction marker or row: %q", csvText)
	}
	if !scrubbed(csvText, "hunter2-secret-value") || containsSecret(csvText) {
		t.Fatalf("log CSV still contains a secret assignment: %q", csvText)
	}
}

func TestValidateSavedSearchQuery(t *testing.T) {
	good := map[string]any{"severity": "error", "module": "finance", "q": "payment",
		"from": "2026-12-01T00:00:00Z", "to": "2026-12-07T00:00:00Z"}
	if err := validateSavedSearchQuery(good); err != nil {
		t.Fatalf("validateSavedSearchQuery(good) = %v, want nil", err)
	}
	for _, bad := range []map[string]any{
		nil,
		{"unknown_key": "x"},
		{"severity": "fatal"},
		{"severity": 3},
		{"from": "not-a-time"},
		{"from": "2026-12-07T00:00:00Z", "to": "2026-12-01T00:00:00Z"},
	} {
		if err := validateSavedSearchQuery(bad); err == nil {
			t.Fatalf("validateSavedSearchQuery(%v) = nil, want an error", bad)
		}
	}
}

func TestExportFilters(t *testing.T) {
	_, _, err := exportFilters(map[string]any{"scope": "audit_events"})
	if err == nil {
		t.Fatal("exportFilters accepted an unknown key")
	}
	_, _, err = exportFilters(map[string]any{"severity": "fatal"})
	if err == nil {
		t.Fatal("exportFilters accepted an invalid severity")
	}
	af, lf, err := exportFilters(map[string]any{
		"from": "2026-12-01T00:00:00Z", "domain": "finance", "severity": "error", "q": "pay"})
	if err != nil {
		t.Fatalf("exportFilters(good) = %v, want nil", err)
	}
	if af.Domain != "finance" || lf.Severity != "error" || lf.Query != "pay" || af.From == nil {
		t.Fatalf("exportFilters parsed wrong: %+v %+v", af, lf)
	}
}

func TestValidSeverity(t *testing.T) {
	for _, good := range []string{"debug", "info", "warn", "error"} {
		if !validSeverity(good) {
			t.Fatalf("validSeverity(%q) = false, want true", good)
		}
	}
	if validSeverity("fatal") || validSeverity("") {
		t.Fatal("validSeverity accepted an invalid severity")
	}
}

func TestPaginate(t *testing.T) {
	p := paginate(1, 20, 0)
	if p.TotalPages != 0 || p.TotalItems != 0 {
		t.Fatalf("paginate(0 items) = %+v, want 0 pages", p)
	}
	p = paginate(2, 20, 41)
	if p.TotalPages != 3 || p.TotalItems != 41 || p.Page != 2 {
		t.Fatalf("paginate(41 items) = %+v, want 3 pages", p)
	}
}

func TestModuleWithoutDBReports503(t *testing.T) {
	mux := http.NewServeMux()
	Module().Routes(mux)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/api/v1/audit/events"},
		{"GET", "/api/v1/audit/events/11111111-1111-1111-1111-111111111111"},
		{"GET", "/api/v1/audit/logs"},
		{"GET", "/api/v1/audit/logs/11111111-1111-1111-1111-111111111111"},
		{"GET", "/api/v1/audit/correlation/corr-1"},
		{"GET", "/api/v1/audit/error-groups"},
		{"GET", "/api/v1/audit/error-groups/11111111-1111-1111-1111-111111111111"},
		{"GET", "/api/v1/audit/saved-searches"},
		{"POST", "/api/v1/audit/saved-searches"},
		{"GET", "/api/v1/audit/saved-searches/11111111-1111-1111-1111-111111111111"},
		{"PATCH", "/api/v1/audit/saved-searches/11111111-1111-1111-1111-111111111111"},
		{"DELETE", "/api/v1/audit/saved-searches/11111111-1111-1111-1111-111111111111"},
		{"POST", "/api/v1/audit/exports"},
		{"GET", "/api/v1/audit/exports/11111111-1111-1111-1111-111111111111"},
		{"GET", "/api/v1/audit/exports/11111111-1111-1111-1111-111111111111/download"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s %s with no database: status %d, want 503", tc.method, tc.path, res.Code)
		}
	}
}
