package core

import (
	"encoding/json"
	"testing"
)

// The fork keeps the platform numbers its API clients already send:
// 3 is Web Push and Huawei is 4 (upstream uses 3 for Huawei).
func TestPlatformNumbersAreStable(t *testing.T) {
	want := map[string]int{
		"ios":     1,
		"android": 2,
		"web":     3,
		"huawei":  4,
	}
	got := map[string]int{
		"ios":     PlatFormIos,
		"android": PlatFormAndroid,
		"web":     PlatFormWeb,
		"huawei":  PlatFormHuawei,
	}
	for name, n := range want {
		if got[name] != n {
			t.Errorf("platform %s = %d, want %d", name, got[name], n)
		}
	}
}

func TestPlatformWeb(t *testing.T) {
	if !PlatformWeb.IsValid() {
		t.Fatal("PlatformWeb must be valid")
	}
	if PlatformWeb.String() != "web" {
		t.Fatalf("String() = %q, want web", PlatformWeb.String())
	}

	p, err := ParsePlatform(" Web ")
	if err != nil || p != PlatformWeb {
		t.Fatalf("ParsePlatform = %v, %v", p, err)
	}

	for _, in := range []string{`"web"`, `3`} {
		var decoded Platform
		if err := json.Unmarshal([]byte(in), &decoded); err != nil || decoded != PlatformWeb {
			t.Errorf("Unmarshal(%s) = %v, %v; want web", in, decoded, err)
		}
	}

	var huawei Platform
	if err := json.Unmarshal([]byte(`4`), &huawei); err != nil || huawei != PlatformHuawei {
		t.Errorf("Unmarshal(4) = %v, %v; want huawei", huawei, err)
	}
}
