// Delivery adapters. One push adapter, one email adapter, one
// SMS adapter; the notifications domain calls them, never any other
// domain (DOMAIN_MAP section 3.12). The interfaces are the seam
// the real providers plug into. No real FCM/APNs credentials exist
// in this repo and none are wired: the push adapter receives the
// device's token *hash*, never the raw token, because the raw token
// lives only in the server-side credential store (see the module
// README for the Firebase Admin Go SDK / FCM HTTP v1 wiring). The
// fake adapter records sends in memory for tests and dev; the
// noop email/SMS adapters report "not configured" instead of
// placeholder success (ADR-013).
package notifications

import (
	"context"
	"errors"
	"sync"
)

// PushMessage is the minimal push payload. It carries the title and
// (privacy-filtered) body only; full detail is fetched from the
// inbox. No token, no secret, and no unnecessary user data.
type PushMessage struct {
	NotificationID string
	UserID         string
	Category       string
	Title          string
	Body           string
	DeepLink       *string
	Data           map[string]string
}

// DeviceTarget is the device a push send addresses. TokenHash is
// the SHA-256 hex of the push token, used to look the raw token up
// in the credential store; the raw token itself never enters this
// package.
type DeviceTarget struct {
	DeviceID  string
	Platform  string
	TokenHash string
}

// PushSendResult is one adapter attempt. Exactly one of Delivered,
// InvalidToken, or Err describes the outcome: delivered means the
// provider accepted the message; invalid token means the provider
// rejected the token permanently (invalid-token cleanup revokes
// the device); Err is a transient failure worth retrying.
type PushSendResult struct {
	Delivered    bool
	InvalidToken bool
	Err          error
}

// PushAdapter sends one push message to one device.
type PushAdapter interface {
	Send(ctx context.Context, device DeviceTarget, msg PushMessage) PushSendResult
}

// EmailMessage is one email send. The recipient is identified by
// user ID; the adapter resolves the address server-side.
type EmailMessage struct {
	UserID  string
	Subject string
	Body    string
}

// EmailAdapter sends one email. No provider is wired.
type EmailAdapter interface {
	Send(ctx context.Context, msg EmailMessage) error
}

// SMSMessage is one SMS send. The recipient is identified by user
// ID; the adapter resolves the number server-side.
type SMSMessage struct {
	UserID string
	Body   string
}

// SMSAdapter sends one SMS. No provider is wired.
type SMSAdapter interface {
	Send(ctx context.Context, msg SMSMessage) error
}

// FakePushSend is one recorded fake push send.
type FakePushSend struct {
	Device    DeviceTarget
	Message   PushMessage
	Delivered bool
}

// FakePushAdapter records every send and always delivers, unless
// a test arms a failure: FailTransient makes the next n sends to a
// device fail transiently, MarkInvalid makes every send to a
// device report an invalid token. It is the test/dev adapter only.
type FakePushAdapter struct {
	mu        sync.Mutex
	sends     []FakePushSend
	transient map[string]int
	invalid   map[string]bool
}

// NewFakePushAdapter returns a fake adapter that delivers everything.
func NewFakePushAdapter() *FakePushAdapter {
	return &FakePushAdapter{
		transient: map[string]int{},
		invalid:   map[string]bool{},
	}
}

// Send records the send and applies any armed failure.
func (f *FakePushAdapter) Send(_ context.Context, device DeviceTarget, msg PushMessage) PushSendResult {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.invalid[device.DeviceID] {
		f.sends = append(f.sends, FakePushSend{Device: device, Message: msg})
		return PushSendResult{InvalidToken: true, Err: errors.New("fake push: token is invalid")}
	}
	if n := f.transient[device.DeviceID]; n > 0 {
		f.transient[device.DeviceID] = n - 1
		f.sends = append(f.sends, FakePushSend{Device: device, Message: msg})
		return PushSendResult{Err: errors.New("fake push: transient failure")}
	}
	f.sends = append(f.sends, FakePushSend{Device: device, Message: msg, Delivered: true})
	return PushSendResult{Delivered: true}
}

// Sends returns a copy of every recorded send, in order.
func (f *FakePushAdapter) Sends() []FakePushSend {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]FakePushSend, len(f.sends))
	copy(out, f.sends)
	return out
}

// FailTransient arms n transient failures for one device.
func (f *FakePushAdapter) FailTransient(deviceID string, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.transient[deviceID] = n
}

// MarkInvalid arms invalid-token failures for one device.
func (f *FakePushAdapter) MarkInvalid(deviceID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.invalid[deviceID] = true
}

// NoopEmailAdapter is the email adapter until a provider is wired.
// It reports "not configured" so a requested email send fails
// visibly instead of pretending to deliver.
type NoopEmailAdapter struct{}

// Send always reports that no email provider is configured.
func (NoopEmailAdapter) Send(_ context.Context, _ EmailMessage) error {
	return errors.New("notifications: email provider is not configured")
}

// NoopSMSAdapter is the SMS adapter until a provider is wired.
type NoopSMSAdapter struct{}

// Send always reports that no SMS provider is configured.
func (NoopSMSAdapter) Send(_ context.Context, _ SMSMessage) error {
	return errors.New("notifications: sms provider is not configured")
}
