// PaymentAdapter isolates every payment-gateway interaction
// behind one interface. The platform never holds gateway
// credentials, keys or merchant secrets, and never stores card
// data: a gateway payment carries only its gateway reference.
// RecordPayment confirms a payment that already happened (cash,
// bank transfer, UPI, cheque, or an external gateway charge);
// RefundPayment moves money back for an approved refund. Both
// take and return minor-unit amounts.
package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// AdapterPaymentRequest is one payment for the adapter to confirm.
type AdapterPaymentRequest struct {
	PaymentID        string
	InvoiceID        string
	StudentID        string
	AmountMinor      int64
	Currency         string
	Method           string
	GatewayReference string
}

// AdapterPaymentResult is the adapter's confirmation.
type AdapterPaymentResult struct {
	GatewayReference string
	Confirmed        bool
}

// AdapterRefundRequest is one approved refund for the adapter.
type AdapterRefundRequest struct {
	RefundID         string
	PaymentID        string
	AmountMinor      int64
	Currency         string
	GatewayReference string
}

// PaymentAdapter is the isolated gateway boundary. Implementations
// must not retain credentials or card data.
type PaymentAdapter interface {
	RecordPayment(ctx context.Context, req AdapterPaymentRequest) (AdapterPaymentResult, error)
	RefundPayment(ctx context.Context, req AdapterRefundRequest) (AdapterPaymentResult, error)
}

// FakePaymentAdapter is the test adapter. It confirms every
// payment and refund with no external call and no credentials.
// A gateway-method payment with no reference gets a synthetic
// reference so the payment still records a gateway trace; the
// reference is opaque and carries no secret.
type FakePaymentAdapter struct{}

// NewFakePaymentAdapter returns the test adapter.
func NewFakePaymentAdapter() *FakePaymentAdapter { return &FakePaymentAdapter{} }

// RecordPayment confirms the payment. Non-gateway methods need no
// gateway reference; a gateway payment without one is given a
// synthetic fake reference.
func (a *FakePaymentAdapter) RecordPayment(_ context.Context, req AdapterPaymentRequest) (AdapterPaymentResult, error) {
	if req.AmountMinor <= 0 {
		return AdapterPaymentResult{}, fmt.Errorf("finance: fake adapter: amount must be positive")
	}
	ref := strings.TrimSpace(req.GatewayReference)
	if ref == "" && req.Method == "gateway" {
		ref = "fake-gw-" + ids.New()
	}
	return AdapterPaymentResult{GatewayReference: ref, Confirmed: true}, nil
}

// RefundPayment confirms the refund. A refund of a gateway payment
// with no gateway reference is still confirmed; the fake adapter
// performs no external movement.
func (a *FakePaymentAdapter) RefundPayment(_ context.Context, req AdapterRefundRequest) (AdapterPaymentResult, error) {
	if req.AmountMinor <= 0 {
		return AdapterPaymentResult{}, fmt.Errorf("finance: fake adapter: refund amount must be positive")
	}
	return AdapterPaymentResult{GatewayReference: req.GatewayReference, Confirmed: true}, nil
}
