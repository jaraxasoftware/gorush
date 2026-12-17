package notify

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/appleboy/gorush/config"
	"github.com/appleboy/gorush/core"
	"github.com/appleboy/gorush/status"
	"github.com/appleboy/gorush/web"
	"github.com/appleboy/gorush/web/webtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newWebConfig returns a config with Web Push enabled and resets the shared
// client so each test builds its own.
func newWebConfig(t *testing.T) *config.ConfYaml {
	t.Helper()

	cfg, err := config.LoadConf()
	require.NoError(t, err)

	cfg.Web.Enabled = true
	cfg.Web.VAPIDPrivateKey, cfg.Web.VAPIDPublicKey = webtest.VAPIDKeys(t)

	// Other tests in this package replace http.DefaultTransport (SetProxy), so
	// give the client its own transport to reach the local fake push service.
	WebClient = web.NewClient(cfg.Web.VAPIDPrivateKey, cfg.Web.VAPIDPublicKey, "")
	WebClient.HTTPClient = &http.Client{Transport: &http.Transport{}, Timeout: 5 * time.Second}
	t.Cleanup(func() { WebClient = nil })

	return cfg
}

func webSubscription(t *testing.T, endpoint string) Subscription {
	t.Helper()

	key, auth := webtest.SubscriptionKeys(t)
	return Subscription{Endpoint: endpoint, Key: key, Auth: auth}
}

// statusByPath answers 201 unless the path names a status, e.g. /410/x.
func statusByPath(path string) int {
	switch {
	case strings.HasPrefix(path, "/410/"):
		return http.StatusGone
	case strings.HasPrefix(path, "/500/"):
		return http.StatusInternalServerError
	default:
		return http.StatusCreated
	}
}

func TestMissingWebVAPIDData(t *testing.T) {
	cfg, _ := config.LoadConf()
	cfg.Android.Enabled = false
	cfg.Web.Enabled = true

	err := CheckPushConf(cfg)
	require.Error(t, err)
	assert.Equal(t, "missing web VAPID data", err.Error())

	cfg.Web.VAPIDPublicKey = "public"
	require.Error(t, CheckPushConf(cfg), "the private key is required too")

	cfg.Web.VAPIDPrivateKey = "private"
	require.NoError(t, CheckPushConf(cfg))
}

func TestWebOnlyConfigIsAccepted(t *testing.T) {
	cfg, _ := config.LoadConf()
	cfg.Android.Enabled = false

	err := CheckPushConf(cfg)
	require.Error(t, err)
	assert.Equal(t, "please enable iOS, Android, Web or Huawei config in yml config", err.Error())
}

func TestInitWebClientRequiresVAPIDData(t *testing.T) {
	cfg := newWebConfig(t)
	cfg.Web.VAPIDPrivateKey = ""
	WebClient = nil

	client, err := InitWebClient(cfg)

	require.Error(t, err)
	assert.Nil(t, client)
}

func TestInitWebClientIsCreatedOnce(t *testing.T) {
	cfg := newWebConfig(t)
	WebClient = nil

	first, err := InitWebClient(cfg)
	require.NoError(t, err)
	require.NotNil(t, first)

	second, err := InitWebClient(cfg)
	require.NoError(t, err)
	assert.Same(t, first, second)
}

func TestCheckMessageWeb(t *testing.T) {
	req := &PushNotification{Platform: core.PlatFormWeb}
	err := CheckMessage(req)
	require.Error(t, err)
	assert.Equal(t, "please provide at least one web push subscription", err.Error())

	// tokens are not a valid target for web
	req.Tokens = []string{"token"}
	require.Error(t, CheckMessage(req))

	req = &PushNotification{
		Platform:      core.PlatFormWeb,
		Subscriptions: []Subscription{{Endpoint: "https://push.example/1", Key: "k", Auth: "a"}},
	}
	require.NoError(t, CheckMessage(req))

	req.Subscriptions = make([]Subscription, 501)
	err = CheckMessage(req)
	require.Error(t, err)
	assert.Equal(t, "subscriptions must not contain more than 500 elements", err.Error())
}

func TestWebNotificationJSONFormat(t *testing.T) {
	// The request format our API clients send for web push.
	body := `{
		"platform": 3,
		"time_to_live": 120,
		"subscriptions": [{"endpoint": "https://push.example/1", "key": "k", "auth": "a"}],
		"data": {"title": "You got message", "message": "Hello World Web!"}
	}`

	var req PushNotification
	require.NoError(t, json.Unmarshal([]byte(body), &req))

	assert.Equal(t, core.PlatFormWeb, req.Platform)
	require.Len(t, req.Subscriptions, 1)
	assert.Equal(t, "https://push.example/1", req.Subscriptions[0].Endpoint)
	assert.Equal(t, "k", req.Subscriptions[0].Key)
	assert.Equal(t, "a", req.Subscriptions[0].Auth)
	require.NotNil(t, req.TimeToLive)
	assert.Equal(t, uint(120), *req.TimeToLive)
	assert.Equal(t, []string{"https://push.example/1"}, req.Targets())
	assert.False(t, req.IsTopic())
}

func TestPushToWebSuccess(t *testing.T) {
	service := webtest.NewPushService(t, statusByPath)
	cfg := newWebConfig(t)

	req := &PushNotification{
		Platform: core.PlatFormWeb,
		Data:     D{"title": "hello"},
		Subscriptions: []Subscription{
			webSubscription(t, service.URL+"/ok/1"),
			webSubscription(t, service.URL+"/ok/2"),
		},
	}

	successBefore := status.StatStorage.GetWebSuccess()
	errorBefore := status.StatStorage.GetWebError()

	resp, err := PushToWeb(context.Background(), req, cfg)

	require.NoError(t, err)
	assert.Empty(t, resp.Logs)
	assert.Len(t, service.Requests(), 2)
	assert.Equal(t, int64(2), status.StatStorage.GetWebSuccess()-successBefore)
	assert.Equal(t, int64(0), status.StatStorage.GetWebError()-errorBefore)
}

func TestPushToWebReportsStatusCodePerSubscription(t *testing.T) {
	service := webtest.NewPushService(t, statusByPath)
	cfg := newWebConfig(t)
	cfg.Log.HideToken = false

	gone := service.URL + "/410/expired"
	req := &PushNotification{
		Platform: core.PlatFormWeb,
		Data:     D{"title": "hello"},
		Subscriptions: []Subscription{
			webSubscription(t, service.URL+"/ok/1"),
			webSubscription(t, gone),
		},
	}

	successBefore := status.StatStorage.GetWebSuccess()
	errorBefore := status.StatStorage.GetWebError()

	resp, err := PushToWeb(context.Background(), req, cfg)

	require.NoError(t, err)
	require.Len(t, resp.Logs, 1)
	assert.Equal(t, core.FailedPush, resp.Logs[0].Type)
	assert.Equal(t, "web", resp.Logs[0].Platform)
	assert.Equal(t, gone, resp.Logs[0].Token)
	assert.Equal(t, "410", resp.Logs[0].Error, "clients read the bare status code to drop expired subscriptions")
	assert.Equal(t, int64(1), status.StatStorage.GetWebSuccess()-successBefore)
	assert.Equal(t, int64(1), status.StatStorage.GetWebError()-errorBefore)
	assert.Len(t, req.Subscriptions, 2, "the request keeps its subscriptions")
}

func TestPushToWebRetriesOnlyFailedSubscriptions(t *testing.T) {
	service := webtest.NewPushService(t, statusByPath)
	cfg := newWebConfig(t)
	cfg.Web.MaxRetry = 2

	req := &PushNotification{
		Platform: core.PlatFormWeb,
		Data:     D{"title": "hello"},
		Subscriptions: []Subscription{
			webSubscription(t, service.URL+"/ok/1"),
			webSubscription(t, service.URL+"/500/broken"),
		},
	}

	resp, err := PushToWeb(context.Background(), req, cfg)

	require.NoError(t, err)
	require.Len(t, resp.Logs, 1, "only the last attempt is reported")
	assert.Equal(t, "500", resp.Logs[0].Error)

	var ok, broken int
	for _, r := range service.Requests() {
		if strings.HasPrefix(r.Path, "/ok/") {
			ok++
		} else {
			broken++
		}
	}
	assert.Equal(t, 1, ok, "delivered subscriptions are not resent")
	assert.Equal(t, 3, broken, "first attempt plus max_retry retries")
}

func TestPushToWebInvalidKeyIsReported(t *testing.T) {
	service := webtest.NewPushService(t, statusByPath)
	cfg := newWebConfig(t)

	req := &PushNotification{
		Platform: core.PlatFormWeb,
		Subscriptions: []Subscription{
			{Endpoint: service.URL + "/ok/1", Key: "not-a-key", Auth: "bad"},
		},
	}

	resp, err := PushToWeb(context.Background(), req, cfg)

	require.NoError(t, err)
	require.Len(t, resp.Logs, 1)
	assert.NotEmpty(t, resp.Logs[0].Error)
	assert.Empty(t, service.Requests())
}

func TestPushToWebWithoutSubscriptions(t *testing.T) {
	cfg := newWebConfig(t)

	resp, err := PushToWeb(context.Background(), &PushNotification{Platform: core.PlatFormWeb}, cfg)

	require.Error(t, err)
	assert.Nil(t, resp)
}

func TestSendNotificationDispatchesWeb(t *testing.T) {
	service := webtest.NewPushService(t, statusByPath)
	cfg := newWebConfig(t)

	req := &PushNotification{
		Platform:      core.PlatFormWeb,
		Data:          D{"title": "hello"},
		Subscriptions: []Subscription{webSubscription(t, service.URL+"/ok/1")},
	}

	resp, err := SendNotification(context.Background(), req, cfg)

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Len(t, service.Requests(), 1)
}
