package finance

import "testing"

// Unit test: the overdue derivation used by the invoice list. It
// needs no database. The rule must match the dashboard reconciliation
// (due_date < today AND outstanding > 0, not void or paid).
func TestEffectiveInvoiceStatus(t *testing.T) {
	const today = "2026-12-10"
	cases := []struct {
		name        string
		status      string
		outstanding int64
		due         string
		want        string
	}{
		{"issued past due reads overdue", "issued", 850000, "2026-06-15", "overdue"},
		{"partially paid past due reads overdue", "partially_paid", 100, "2026-06-15", "overdue"},
		{"issued due today is not overdue", "issued", 850000, today, "issued"},
		{"issued due in future stays issued", "issued", 850000, "2027-01-01", "issued"},
		{"paid invoice is never overdue", "paid", 0, "2026-06-15", "paid"},
		{"past due with nothing outstanding is not overdue", "issued", 0, "2026-06-15", "issued"},
		{"void is never overdue", "void", 850000, "2026-06-15", "void"},
		{"draft is not derived", "draft", 850000, "2026-06-15", "draft"},
		{"stored overdue stays overdue", "overdue", 850000, "2027-01-01", "overdue"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveInvoiceStatus(tc.status, tc.outstanding, tc.due, today); got != tc.want {
				t.Fatalf("effectiveInvoiceStatus(%q, %d, %q) = %q, want %q", tc.status, tc.outstanding, tc.due, got, tc.want)
			}
		})
	}
}
