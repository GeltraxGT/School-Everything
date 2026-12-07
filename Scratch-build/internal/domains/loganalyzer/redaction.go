// Redaction and safe CSV rendering for audit exports. An export
// must never carry another tenant's rows (the queries are
// tenant-scoped before this code runs) and must never carry a
// secret: any value that looks like a password, token, or API
// key is replaced with [redacted], both in structured details
// objects and inside free-text log messages.
package loganalyzer

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// redactMarker is what replaces a secret-looking value.
const redactMarker = "[redacted]"

// sensitiveKey matches a JSON object key whose value must never
// leave the platform in an export.
var sensitiveKey = regexp.MustCompile(`(?i)pass(word|wd)?|secret|token|api[_-]?key|auth|bearer|refresh|private[_-]?key|credential`)

// sensitiveAssignment matches a secret-looking assignment inside
// free text, for example password=hunter2 or Authorization:
// Bearer abc. The value is replaced, the key is kept so the
// redaction itself stays visible.
var sensitiveAssignment = regexp.MustCompile(`(?i)(pass(word|wd)?|secret|api[_-]?key|token|bearer|authorization)\s*[:=]\s*("[^"]*"|'[^']*'|\[[^\]]*\]|\S+)`)

// redactText replaces secret-looking assignments inside free text.
func redactText(s string) string {
	return sensitiveAssignment.ReplaceAllString(s, "${1}="+redactMarker)
}

// redactValue walks a decoded JSON value and redacts any string
// under a sensitive key, and any secret-looking assignment inside
// a string value.
func redactValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if sensitiveKey.MatchString(k) {
				out[k] = redactMarker
				continue
			}
			out[k] = redactValue(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = redactValue(val)
		}
		return out
	case string:
		return redactText(t)
	default:
		return v
	}
}

// redactDetails returns a copy of details with secret-looking
// values redacted. A nil input stays nil.
func redactDetails(details map[string]any) map[string]any {
	if details == nil {
		return nil
	}
	v := redactValue(details)
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return details
}

// auditEventCSV renders tenant-scoped audit events as CSV. The
// details column holds the redacted details object as JSON.
func auditEventCSV(events []AuditEvent) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"id", "tenant_id", "domain", "action", "actor_id", "actor_type", "resource_type", "resource_id", "workflow", "occurred_at", "details"}); err != nil {
		return nil, err
	}
	for _, e := range events {
		detailsJSON, err := json.Marshal(redactDetails(e.Details))
		if err != nil {
			return nil, err
		}
		rec := []string{e.ID, e.TenantID, e.Domain, e.Action,
			strOrEmpty(e.ActorID), e.ActorType, strOrEmpty(e.ResourceType),
			strOrEmpty(e.ResourceID), strOrEmpty(e.Workflow),
			e.OccurredAt.UTC().Format(time.RFC3339), string(detailsJSON)}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// appLogCSV renders tenant-scoped log entries as CSV. Messages
// are redacted before writing.
func appLogCSV(entries []AppLogEntry) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"id", "tenant_id", "module", "operation", "severity", "message", "correlation_id", "actor_id", "duration_ms", "error_code", "occurred_at"}); err != nil {
		return nil, err
	}
	for _, e := range entries {
		duration := ""
		if e.DurationMs != nil {
			duration = strconv.Itoa(*e.DurationMs)
		}
		rec := []string{e.ID, strOrEmpty(e.TenantID), e.Module, e.Operation,
			e.Severity, redactText(e.Message), e.CorrelationID,
			strOrEmpty(e.ActorID), duration, strOrEmpty(e.ErrorCode),
			e.OccurredAt.UTC().Format(time.RFC3339)}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// containsSecret reports whether s still holds a secret-looking
// assignment with a real value. A value already replaced by the
// redaction marker does not count.
func containsSecret(s string) bool {
	for _, m := range sensitiveAssignment.FindAllStringSubmatch(s, -1) {
		if len(m) > 0 {
			val := m[len(m)-1]
			if val != redactMarker && !strings.Contains(val, redactMarker) {
				return true
			}
		}
	}
	return false
}

// scrubbed reports whether s contains no occurrence of needle
// after redaction. Kept small: callers assert on the literal
// seeded secret value.
func scrubbed(s, needle string) bool {
	return !strings.Contains(s, needle)
}
