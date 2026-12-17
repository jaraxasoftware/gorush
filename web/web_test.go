package web_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/appleboy/gorush/web"
	"github.com/appleboy/gorush/web/webtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newNotification(t *testing.T, endpoint string) *web.Notification {
	t.Helper()

	key, auth := webtest.SubscriptionKeys(t)
	payload := map[string]any{"title": "hello", "message": "world"}

	return &web.Notification{
		Subscription: &web.Subscription{Endpoint: endpoint, Key: key, Auth: auth},
		Payload:      &payload,
	}
}

func TestPushSuccess(t *testing.T) {
	service := webtest.NewPushService(t, func(string) int { return http.StatusCreated })
	private, public := webtest.VAPIDKeys(t)
	client := web.NewClient(private, public, "push@example.org")

	resp, err := client.Push(context.Background(), newNotification(t, service.URL+"/ok/1"))

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	requests := service.Requests()
	require.Len(t, requests, 1)
	assert.Equal(t, "/ok/1", requests[0].Path)
	assert.Equal(t, "2419200", requests[0].TTL, "default TTL is four weeks")
	assert.Equal(t, "aes128gcm", requests[0].Encoding, "payload must be encrypted")
	assert.True(t, strings.HasPrefix(requests[0].Authorization, "vapid "), "request must be VAPID signed")
	assert.Contains(t, requests[0].Authorization, "k="+public)
	assert.Positive(t, requests[0].BodyLen)
}

func TestPushCustomTimeToLive(t *testing.T) {
	service := webtest.NewPushService(t, func(string) int { return http.StatusCreated })
	private, public := webtest.VAPIDKeys(t)
	client := web.NewClient(private, public, "")

	n := newNotification(t, service.URL+"/ok/1")
	ttl := uint(60)
	n.TimeToLive = &ttl

	_, err := client.Push(context.Background(), n)

	require.NoError(t, err)
	assert.Equal(t, "60", service.Requests()[0].TTL)
}

func TestPushRejectedReturnsStatusCode(t *testing.T) {
	service := webtest.NewPushService(t, func(string) int { return http.StatusGone })
	private, public := webtest.VAPIDKeys(t)
	client := web.NewClient(private, public, "")

	resp, err := client.Push(context.Background(), newNotification(t, service.URL+"/gone"))

	require.Error(t, err)
	require.NotNil(t, resp, "the response must come back so callers can read the status code")
	assert.Equal(t, http.StatusGone, resp.StatusCode)
	assert.Equal(t, "push service says hi", resp.Body)
}

func TestPushInvalidSubscriptionKey(t *testing.T) {
	service := webtest.NewPushService(t, func(string) int { return http.StatusCreated })
	private, public := webtest.VAPIDKeys(t)
	client := web.NewClient(private, public, "")

	n := newNotification(t, service.URL+"/ok/1")
	n.Subscription.Key = "not-a-key"

	resp, err := client.Push(context.Background(), n)

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Empty(t, service.Requests(), "nothing must be sent with an invalid key")
}

func TestPushMissingSubscription(t *testing.T) {
	client := web.NewClient("private", "public", "")

	_, err := client.Push(context.Background(), &web.Notification{})

	require.Error(t, err)
}

func TestPushCancelledContext(t *testing.T) {
	service := webtest.NewPushService(t, func(string) int { return http.StatusCreated })
	private, public := webtest.VAPIDKeys(t)
	client := web.NewClient(private, public, "")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.Push(ctx, newNotification(t, service.URL+"/ok/1"))

	require.Error(t, err)
}
