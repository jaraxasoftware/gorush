// Package webtest provides helpers to test Web Push delivery without
// reaching a real push service.
package webtest

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// Request is what the fake push service received.
type Request struct {
	Path          string
	Authorization string
	TTL           string
	Encoding      string
	BodyLen       int64
}

// PushService is a fake push service. Requests to /ok/... answer 201 Created,
// requests to /status/<code> are handled by the Handler given to NewPushService.
type PushService struct {
	*httptest.Server
	mu       sync.Mutex
	requests []Request
}

// NewPushService starts a fake push service answering with statusFor(path).
func NewPushService(t *testing.T, statusFor func(path string) int) *PushService {
	t.Helper()

	s := &PushService{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, Request{
			Path:          r.URL.Path,
			Authorization: r.Header.Get("Authorization"),
			TTL:           r.Header.Get("TTL"),
			Encoding:      r.Header.Get("Content-Encoding"),
			BodyLen:       r.ContentLength,
		})
		s.mu.Unlock()

		w.WriteHeader(statusFor(r.URL.Path))
		_, _ = w.Write([]byte("push service says hi"))
	}))
	t.Cleanup(s.Close)

	return s
}

// Requests returns a copy of the requests received so far.
func (s *PushService) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

// VAPIDKeys returns a fresh VAPID key pair.
func VAPIDKeys(t *testing.T) (privateKey, publicKey string) {
	t.Helper()

	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	return privateKey, publicKey
}

// SubscriptionKeys returns valid browser-side keys (p256dh and auth) as a
// real PushSubscription would carry them.
func SubscriptionKeys(t *testing.T) (p256dh, auth string) {
	t.Helper()

	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}

	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		base64.RawURLEncoding.EncodeToString(secret)
}
