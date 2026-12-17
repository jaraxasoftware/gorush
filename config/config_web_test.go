package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// deployedConfig mirrors the shape of the config.yml our Helm chart renders:
// quoted booleans, numeric gRPC port, obsolete keys (apikey) and a trailing
// stray key. Loading it must keep working across upstream syncs.
const deployedConfig = `
core:
  enabled: true
  port: "8088"
  sync: true
  feedback_header:
    - x-gorush-token:test
grpc:
  enabled: false
  port: 50051
api:
  push_uri: "/send"
  stat_app_uri: "/stat/app"
android:
  enabled: true
  apikey: "obsolete"
  key_path: "/certificates/push-firebase-v2.json"
ios:
  enabled: true
  key_path: "/certificates/push.p12"
  password: "changeme"
  production: "true"
  key_type: "p12"
  max_concurrent_pushes: 100
web:
  enabled: true
  vapid_public_key: "public"
  vapid_private_key: "private"
  apikey: "obsolete"
  max_retry: 2
log:
  hide_token: false
Events:  <none>
`

func TestDeployedConfigStillLoads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	require.NoError(t, os.WriteFile(path, []byte(deployedConfig), 0o600))

	cfg, err := LoadConf(path)
	require.NoError(t, err)
	require.NoError(t, ValidateConfig(cfg))

	assert.True(t, cfg.Core.Sync)
	assert.Equal(t, []string{"x-gorush-token:test"}, cfg.Core.FeedbackHeader)
	assert.Equal(t, "50051", cfg.GRPC.Port)
	assert.Equal(t, "/send", cfg.API.PushURI)
	assert.Equal(t, "/stat/app", cfg.API.StatAppURI)
	assert.Equal(t, "/healthz", cfg.API.HealthURI, "unset keys keep their defaults")

	assert.True(t, cfg.Android.Enabled)
	assert.Equal(t, "/certificates/push-firebase-v2.json", cfg.Android.KeyPath)

	assert.True(t, cfg.Ios.Enabled)
	assert.True(t, cfg.Ios.Production, `quoted "true" must still be read as a boolean`)
	assert.Equal(t, "p12", cfg.Ios.KeyType)
	assert.Equal(t, uint(100), cfg.Ios.MaxConcurrentPushes)

	assert.True(t, cfg.Web.Enabled)
	assert.Equal(t, "public", cfg.Web.VAPIDPublicKey)
	assert.Equal(t, "private", cfg.Web.VAPIDPrivateKey)
	assert.Equal(t, 2, cfg.Web.MaxRetry)
	assert.Empty(t, cfg.Web.Subscriber)
	assert.False(t, cfg.Log.HideToken)
}

func TestWebDefaults(t *testing.T) {
	cfg, err := LoadConf()
	require.NoError(t, err)

	assert.False(t, cfg.Web.Enabled)
	assert.Empty(t, cfg.Web.VAPIDPublicKey)
	assert.Empty(t, cfg.Web.VAPIDPrivateKey)
	assert.Zero(t, cfg.Web.MaxRetry)
}

func TestWebConfigFromEnv(t *testing.T) {
	t.Setenv("GORUSH_WEB_ENABLED", "true")
	t.Setenv("GORUSH_WEB_VAPID_PUBLIC_KEY", "env-public")
	t.Setenv("GORUSH_WEB_VAPID_PRIVATE_KEY", "env-private")
	t.Setenv("GORUSH_WEB_SUBSCRIBER", "push@example.org")
	t.Setenv("GORUSH_WEB_MAX_RETRY", "3")

	cfg, err := LoadConf()
	require.NoError(t, err)

	assert.True(t, cfg.Web.Enabled)
	assert.Equal(t, "env-public", cfg.Web.VAPIDPublicKey)
	assert.Equal(t, "env-private", cfg.Web.VAPIDPrivateKey)
	assert.Equal(t, "push@example.org", cfg.Web.Subscriber)
	assert.Equal(t, 3, cfg.Web.MaxRetry)
}

func TestSanitizedCopyRedactsVAPIDPrivateKey(t *testing.T) {
	cfg, err := LoadConf()
	require.NoError(t, err)
	cfg.Web.VAPIDPublicKey = "public"
	cfg.Web.VAPIDPrivateKey = "private"

	sanitized := cfg.SanitizedCopy()

	assert.Equal(t, "[REDACTED]", sanitized.Web.VAPIDPrivateKey)
	assert.Equal(t, "public", sanitized.Web.VAPIDPublicKey, "the public key is not a secret")
	assert.Equal(t, "private", cfg.Web.VAPIDPrivateKey, "the original config is untouched")
}
