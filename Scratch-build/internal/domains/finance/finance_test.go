package finance

import (
	"context"
	"testing"
)

// Unit tests: money conversion and the fake adapter. No database
// is needed, so these run without TEST_DATABASE_URL.

func TestMajorToMinor(t *testing.T) {
	cases := []struct {
		amount float64
		want   int64
		ok     bool
	}{
		{0, 0, true},
		{1, 100, true},
		{99.99, 9999, true},
		{8500, 850000, true},
		{0.01, 1, true},
		{-1, 0, false},
		{10.005, 0, false},
		{0.001, 0, false},
	}
	for _, tc := range cases {
		got, err := MajorToMinor(tc.amount)
		if tc.ok && err != nil {
			t.Errorf("MajorToMinor(%v): unexpected error %v", tc.amount, err)
		}
		if tc.ok && got != tc.want {
			t.Errorf("MajorToMinor(%v) = %d, want %d", tc.amount, got, tc.want)
		}
		if !tc.ok && err == nil {
			t.Errorf("MajorToMinor(%v): want error, got %d", tc.amount, got)
		}
	}
	if got := MinorToMajor(9999); got != 99.99 {
		t.Errorf("MinorToMajor(9999) = %v, want 99.99", got)
	}
	if got := MinorToMajor(850000); got != 8500 {
		t.Errorf("MinorToMajor(850000) = %v, want 8500", got)
	}
}

func TestValidCurrency(t *testing.T) {
	if !validCurrency("INR") || !validCurrency("USD") {
		t.Error("valid currency rejected")
	}
	for _, bad := range []string{"inr", "IN", "INRR", "I1R", "", "IN "} {
		if validCurrency(bad) {
			t.Errorf("invalid currency accepted: %q", bad)
		}
	}
	if got := normalizeCurrency(" inr "); got != "INR" {
		t.Errorf("normalizeCurrency = %q, want INR", got)
	}
}

func TestFingerprintDeterministic(t *testing.T) {
	a := fingerprint(paymentCreateFingerprint{InvoiceID: "x", StudentID: "y", Amount: 10, Currency: "INR", Method: "cash"})
	b := fingerprint(paymentCreateFingerprint{InvoiceID: "x", StudentID: "y", Amount: 10, Currency: "INR", Method: "cash"})
	c := fingerprint(paymentCreateFingerprint{InvoiceID: "x", StudentID: "y", Amount: 11, Currency: "INR", Method: "cash"})
	if a != b {
		t.Error("same request fingerprints differ")
	}
	if a == c {
		t.Error("different request fingerprints match")
	}
	if a == "" {
		t.Error("empty fingerprint")
	}
}

func TestFakePaymentAdapter(t *testing.T) {
	a := NewFakePaymentAdapter()
	res, err := a.RecordPayment(context.Background(), AdapterPaymentRequest{
		PaymentID: "p1", InvoiceID: "i1", StudentID: "s1",
		AmountMinor: 5000, Currency: "INR", Method: "cash",
	})
	if err != nil || !res.Confirmed || res.GatewayReference != "" {
		t.Fatalf("cash payment: res %+v err %v", res, err)
	}
	res, err = a.RecordPayment(context.Background(), AdapterPaymentRequest{
		PaymentID: "p2", InvoiceID: "i1", StudentID: "s1",
		AmountMinor: 5000, Currency: "INR", Method: "gateway",
	})
	if err != nil || !res.Confirmed || res.GatewayReference == "" {
		t.Fatalf("gateway payment without reference: res %+v err %v", res, err)
	}
	if _, err := a.RecordPayment(context.Background(), AdapterPaymentRequest{AmountMinor: 0}); err == nil {
		t.Error("zero amount accepted by fake adapter")
	}
	res, err = a.RefundPayment(context.Background(), AdapterRefundRequest{
		RefundID: "r1", PaymentID: "p1", AmountMinor: 1000, Currency: "INR",
	})
	if err != nil || !res.Confirmed {
		t.Fatalf("refund: res %+v err %v", res, err)
	}
	if _, err := a.RefundPayment(context.Background(), AdapterRefundRequest{AmountMinor: -5}); err == nil {
		t.Error("negative refund accepted by fake adapter")
	}
}

func TestValidUUIDAndDate(t *testing.T) {
	if !validUUID("12345678-1234-1234-1234-123456789012") {
		t.Error("valid UUID rejected")
	}
	for _, bad := range []string{"", "1234", "12345678-1234-1234-1234-12345678901g", "12345678123412341234123456789012"} {
		if validUUID(bad) {
			t.Errorf("invalid UUID accepted: %q", bad)
		}
	}
	if !validDate("2027-03-31") || validDate("31-03-2027") || validDate("2027-13-01") {
		t.Error("date validation wrong")
	}
}
