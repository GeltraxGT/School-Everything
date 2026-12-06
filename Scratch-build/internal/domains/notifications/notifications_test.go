// Unit tests for the notifications domain: template rendering,
// quiet-hours math, token hashing, adapter behavior, and the
// no-database 503 surface. No database is needed here.
package notifications

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRenderTemplateDefaultAndLocale(t *testing.T) {
	tmpl := &NotificationTemplate{
		DefaultTitleTemplate: "Results for {{student}}",
		DefaultBodyTemplate:  "You scored {{marks}} in {{subject}}.",
		Locales: []TemplateLocale{
			{Locale: "hi", TitleTemplate: "{{student}} के परिणाम", BodyTemplate: "{{subject}} में {{marks}} अंक।"},
		},
	}
	title, body, err := RenderTemplate(tmpl, "en", map[string]string{
		"student": "Riya", "marks": "88", "subject": "Mathematics",
	})
	if err != nil {
		t.Fatalf("render default: %v", err)
	}
	if title != "Results for Riya" || body != "You scored 88 in Mathematics." {
		t.Fatalf("render default = %q / %q, want rendered title/body", title, body)
	}
	title, body, err = RenderTemplate(tmpl, "hi", map[string]string{
		"student": "Riya", "marks": "88", "subject": "Mathematics",
	})
	if err != nil {
		t.Fatalf("render locale: %v", err)
	}
	if title != "Riya के परिणाम" || body != "Mathematics में 88 अंक।" {
		t.Fatalf("render hi = %q / %q, want Hindi variant", title, body)
	}
}

func TestRenderTemplateMissingVariableFails(t *testing.T) {
	tmpl := &NotificationTemplate{
		DefaultTitleTemplate: "Hello {{name}}",
		DefaultBodyTemplate:  "Welcome.",
	}
	if _, _, err := RenderTemplate(tmpl, "en", map[string]string{}); err == nil {
		t.Fatal("render with missing variable: got nil error, want validation failure")
	} else if !strings.Contains(err.Error(), "name") {
		t.Fatalf("render missing variable error = %v, want it to name the variable", err)
	}
	// Extra variables are ignored.
	if _, _, err := RenderTemplate(tmpl, "en", map[string]string{"name": "Asha", "unused": "x"}); err != nil {
		t.Fatalf("render with extra variable: %v", err)
	}
	// Unknown locale falls back to the default.
	title, _, err := RenderTemplate(tmpl, "fr", map[string]string{"name": "Asha"})
	if err != nil || title != "Hello Asha" {
		t.Fatalf("render unknown locale = %q, %v, want default fallback", title, err)
	}
}

func TestValidateTemplateText(t *testing.T) {
	for _, bad := range []string{"Hello {{name", "Hello name}}", "Hello {{1name}}", "Hello {{ name }}x }}"} {
		if err := validateTemplateText(bad, "title"); err == nil {
			t.Fatalf("validate %q: got nil error, want validation failure", bad)
		}
	}
	for _, good := range []string{"Hello {{name}}", "No placeholders", "{{a}} and {{b_c2}}"} {
		if err := validateTemplateText(good, "title"); err != nil {
			t.Fatalf("validate %q: %v", good, err)
		}
	}
}

func TestInQuietHours(t *testing.T) {
	mk := func(start, end, tz string) *NotificationPreferences {
		return &NotificationPreferences{
			QuietHoursStart: &start, QuietHoursEnd: &end, QuietHoursTimezone: &tz,
		}
	}
	utc := "UTC"
	day := mk("22:00", "07:00", utc) // overnight window
	// 23:30 UTC is inside 22:00-07:00.
	if !inQuietHours(day, time.Date(2026, 12, 6, 23, 30, 0, 0, time.UTC)) {
		t.Fatal("23:30 inside overnight quiet hours 22:00-07:00: got false, want true")
	}
	// 06:30 UTC is inside the overnight window too.
	if !inQuietHours(day, time.Date(2026, 12, 6, 6, 30, 0, 0, time.UTC)) {
		t.Fatal("06:30 inside overnight quiet hours 22:00-07:00: got false, want true")
	}
	// 12:00 UTC is outside it.
	if inQuietHours(day, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("12:00 outside overnight quiet hours 22:00-07:00: got true, want false")
	}
	// Daytime window 13:00-14:00.
	daytime := mk("13:00", "14:00", "UTC")
	if !inQuietHours(daytime, time.Date(2026, 12, 6, 13, 30, 0, 0, time.UTC)) {
		t.Fatal("13:30 inside quiet hours 13:00-14:00: got false, want true")
	}
	if inQuietHours(daytime, time.Date(2026, 12, 6, 14, 0, 0, 0, time.UTC)) {
		t.Fatal("14:00 at the end boundary: got true, want false (end is exclusive)")
	}
	// No quiet hours at all.
	none := &NotificationPreferences{}
	if inQuietHours(none, time.Date(2026, 12, 6, 23, 30, 0, 0, time.UTC)) {
		t.Fatal("no quiet hours set: got true, want false")
	}
	// Timezone evaluation: 22:00-07:00 Asia/Kolkata is 16:30-01:30 UTC.
	kolkata := mk("22:00", "07:00", "Asia/Kolkata")
	if !inQuietHours(kolkata, time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC)) {
		t.Fatal("17:00 UTC = 22:30 IST inside Kolkata quiet hours: got false, want true")
	}
	if inQuietHours(kolkata, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("12:00 UTC = 17:30 IST outside Kolkata quiet hours: got true, want false")
	}
}

func TestParseHHMM(t *testing.T) {
	for _, bad := range []string{"24:00", "9:00", "09:60", "ab:cd", "", "09:00:00"} {
		if _, err := parseHHMM(bad); err == nil {
			t.Fatalf("parseHHMM(%q): got nil error, want validation failure", bad)
		}
	}
	if m, err := parseHHMM("09:30"); err != nil || m != 570 {
		t.Fatalf("parseHHMM(09:30) = %d, %v, want 570, nil", m, err)
	}
}

func TestHashToken(t *testing.T) {
	h1 := hashToken("fcm-token-abc")
	h2 := hashToken("fcm-token-abc")
	if h1 != h2 {
		t.Fatal("hashToken is not deterministic")
	}
	if h1 == "fcm-token-abc" {
		t.Fatal("hashToken returned the raw token")
	}
	if len(h1) != 64 {
		t.Fatalf("hashToken length = %d, want 64 (SHA-256 hex)", len(h1))
	}
	if hashToken("fcm-token-abd") == h1 {
		t.Fatal("different tokens hash the same")
	}
}

func TestDefaultRetryBackoff(t *testing.T) {
	b1 := defaultRetryBackoff(1)
	b2 := defaultRetryBackoff(2)
	if b1 <= 0 || b2 <= b1 {
		t.Fatalf("backoff not increasing: attempts=1 %v, attempts=2 %v", b1, b2)
	}
	if got := defaultRetryBackoff(100); got > 10*time.Minute {
		t.Fatalf("backoff uncapped: %v, want at most 10m", got)
	}
}

func TestFakePushAdapter(t *testing.T) {
	f := NewFakePushAdapter()
	ctx := context.Background()
	dev := DeviceTarget{DeviceID: "dev-1", Platform: "android", TokenHash: "abc"}
	msg := PushMessage{NotificationID: "n-1", Title: "Hi"}
	if res := f.Send(ctx, dev, msg); !res.Delivered || res.Err != nil {
		t.Fatalf("fake send = %+v, want delivered", res)
	}
	if len(f.Sends()) != 1 || f.Sends()[0].Message.Title != "Hi" {
		t.Fatalf("fake sends = %+v, want 1 recorded send", f.Sends())
	}
	f.FailTransient("dev-1", 2)
	if res := f.Send(ctx, dev, msg); res.Delivered || res.Err == nil || res.InvalidToken {
		t.Fatalf("transient failure = %+v, want transient error", res)
	}
	if res := f.Send(ctx, dev, msg); res.Delivered || res.Err == nil {
		t.Fatalf("second transient failure = %+v, want transient error", res)
	}
	if res := f.Send(ctx, dev, msg); !res.Delivered {
		t.Fatalf("after transient budget: %+v, want delivered", res)
	}
	f.MarkInvalid("dev-1")
	if res := f.Send(ctx, dev, msg); !res.InvalidToken {
		t.Fatalf("invalid token = %+v, want InvalidToken", res)
	}
}

func TestNoopAdaptersReportNotConfigured(t *testing.T) {
	ctx := context.Background()
	if err := (NoopEmailAdapter{}).Send(ctx, EmailMessage{UserID: "u", Subject: "s", Body: "b"}); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("noop email send error = %v, want 'not configured'", err)
	}
	if err := (NoopSMSAdapter{}).Send(ctx, SMSMessage{UserID: "u", Body: "b"}); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("noop sms send error = %v, want 'not configured'", err)
	}
}

func TestOptionalStringUnmarshal(t *testing.T) {
	var req NotificationPreferencesUpdateRequest
	if err := json.Unmarshal([]byte(`{"push_enabled": false}`), &req); err != nil {
		t.Fatalf("unmarshal update without quiet hours: %v", err)
	}
	if req.QuietHoursStart.Present {
		t.Fatal("absent quiet_hours_start reported Present")
	}
	if err := json.Unmarshal([]byte(`{"quiet_hours_start": null, "quiet_hours_end": null}`), &req); err != nil {
		t.Fatalf("unmarshal null quiet hours: %v", err)
	}
	if !req.QuietHoursStart.Present || req.QuietHoursStart.Value != nil {
		t.Fatal("null quiet_hours_start must be Present with a nil value")
	}
	if err := json.Unmarshal([]byte(`{"quiet_hours_start": "22:00"}`), &req); err != nil {
		t.Fatalf("unmarshal quiet hours value: %v", err)
	}
	if !req.QuietHoursStart.Present || req.QuietHoursStart.Value == nil || *req.QuietHoursStart.Value != "22:00" {
		t.Fatalf("quiet_hours_start = %+v, want Present 22:00", req.QuietHoursStart)
	}
}

func TestValidUUID(t *testing.T) {
	if !validUUID("123e4567-e89b-12d3-a456-426614174000") {
		t.Fatal("valid UUID rejected")
	}
	for _, bad := range []string{"", "not-a-uuid", "123e4567e89b12d3a456426614174000", "123e4567-e89b-12d3-a456-42661417400g"} {
		if validUUID(bad) {
			t.Fatalf("validUUID(%q) = true, want false", bad)
		}
	}
}

func TestModuleWithoutDatabaseReturns503(t *testing.T) {
	mux := http.NewServeMux()
	Module().Routes(mux)
	for _, path := range []string{
		"/api/v1/notifications/inbox",
		"/api/v1/notifications/preferences",
		"/api/v1/notifications/templates",
		"/api/v1/notifications/devices",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET %s without database = %d, want 503", path, res.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(res.Body.Bytes(), &body)
		if e, ok := body["error"].(map[string]any); !ok || e["code"] != "notifications.database_unavailable" {
			t.Fatalf("GET %s body = %s, want notifications.database_unavailable", path, res.Body.String())
		}
	}
}
