// Unit tests for the communication domain rules that need no
// database: UUID validation, the per-sender rate limiter, the
// local storage adapter shape, attachment type allowlisting, and
// restriction expiry.
package communication

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestValidUUID(t *testing.T) {
	good := "123e4567-e89b-12d3-a456-426614174000"
	if !validUUID(good) {
		t.Fatalf("validUUID(%q) = false, want true", good)
	}
	for _, bad := range []string{
		"", "not-a-uuid", "123e4567-e89b-12d3-a456-42661417400",
		"123e4567e89b12d3a456426614174000",
		"123e4567-e89b-12d3-a456-42661417400g",
		"g23e4567-e89b-12d3-a456-426614174000",
	} {
		if validUUID(bad) {
			t.Fatalf("validUUID(%q) = true, want false", bad)
		}
	}
}

func TestSendLimiter(t *testing.T) {
	l := newSendLimiter(2, time.Minute)
	key := "tenant:user"
	if !l.allow(key) || !l.allow(key) {
		t.Fatal("limiter refused a send inside the limit")
	}
	if l.allow(key) {
		t.Fatal("limiter allowed a third send over a limit of 2")
	}
	if !l.allow("tenant:other-user") {
		t.Fatal("limiter applied one sender's budget to another sender")
	}
}

func TestSendLimiterWindowAgesOut(t *testing.T) {
	l := newSendLimiter(1, 10*time.Millisecond)
	if !l.allow("tenant:user") {
		t.Fatal("limiter refused the first send")
	}
	if l.allow("tenant:user") {
		t.Fatal("limiter allowed a second send inside the window")
	}
	time.Sleep(15 * time.Millisecond)
	if !l.allow("tenant:user") {
		t.Fatal("limiter did not age out the old send after the window")
	}
}

func TestLocalAdapterURLs(t *testing.T) {
	a := NewLocalAdapter()
	ctx := context.Background()
	up, exp, err := a.SignedUploadURL(ctx, "conversations/c/att.jpg", "image/jpeg", 1024)
	if err != nil {
		t.Fatalf("SignedUploadURL: %v", err)
	}
	if !strings.HasPrefix(up, "https://storage.local/upload/conversations/c/att.jpg") {
		t.Fatalf("upload URL = %q, want the local placeholder host and object key", up)
	}
	if !strings.Contains(up, "adapter=local") {
		t.Fatalf("upload URL = %q, want the local-adapter marker", up)
	}
	if time.Until(exp) > 16*time.Minute || time.Until(exp) < 14*time.Minute {
		t.Fatalf("upload URL expiry = %v, want ~15 minutes", exp)
	}
	down, exp, err := a.SignedDownloadURL(ctx, "conversations/c/att.jpg")
	if err != nil {
		t.Fatalf("SignedDownloadURL: %v", err)
	}
	if !strings.HasPrefix(down, "https://storage.local/download/conversations/c/att.jpg") {
		t.Fatalf("download URL = %q, want the local placeholder host and object key", down)
	}
	if time.Until(exp) > 16*time.Minute || time.Until(exp) < 14*time.Minute {
		t.Fatalf("download URL expiry = %v, want ~15 minutes", exp)
	}
}

func TestAllowedAttachmentTypes(t *testing.T) {
	for _, good := range []string{
		"image/jpeg", "image/png", "image/gif", "image/webp",
		"application/pdf", "text/plain",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	} {
		if _, ok := allowedAttachmentTypes[good]; !ok {
			t.Fatalf("allowedAttachmentTypes missing %q", good)
		}
	}
	for _, bad := range []string{
		"application/octet-stream", "video/mp4", "audio/mpeg",
		"application/x-executable", "text/html", "",
	} {
		if _, ok := allowedAttachmentTypes[bad]; ok {
			t.Fatalf("allowedAttachmentTypes accepts %q, want rejection", bad)
		}
	}
	if maxAttachmentBytes != 25*1024*1024 {
		t.Fatalf("maxAttachmentBytes = %d, want 25 MiB", maxAttachmentBytes)
	}
}

func TestRestrictedNow(t *testing.T) {
	if restrictedNow(nil) {
		t.Fatal("restrictedNow(nil) = true, want false")
	}
	open := &memberRow{IsRestricted: false}
	if restrictedNow(open) {
		t.Fatal("restrictedNow(unrestricted) = true, want false")
	}
	indefinite := &memberRow{IsRestricted: true}
	if !restrictedNow(indefinite) {
		t.Fatal("restrictedNow(indefinite restriction) = false, want true")
	}
	future := time.Now().Add(time.Hour)
	active := &memberRow{IsRestricted: true, RestrictedUntil: &future}
	if !restrictedNow(active) {
		t.Fatal("restrictedNow(future expiry) = false, want true")
	}
	past := time.Now().Add(-time.Hour)
	expired := &memberRow{IsRestricted: true, RestrictedUntil: &past}
	if restrictedNow(expired) {
		t.Fatal("restrictedNow(expired restriction) = true, want false")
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
