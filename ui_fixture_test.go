package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// Test-only local Nexus contract; the release executable has no alternate upstream endpoints.
func TestPreviewHarness(t *testing.T) {
	out := os.Getenv("MODFOLIO_UI_READY")
	if out == "" {
		t.Skip("manual browser test only")
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apikey") != "only-a-test-fixture" {
			http.Error(w, "denied", 401)
			return
		}
		switch {
		case r.URL.Path == "/v2/graphql":
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"mods": map[string]any{"nodes": []any{map[string]any{"modId": 42, "name": "协议测试条目", "author": "虚构作者", "downloads": 176, "summary": "回环数据", "game": map[string]any{"domainName": "stardewvalley", "name": "星露谷物语"}}}, "totalCount": 1}}})
		case r.URL.Path == "/v1/users/validate.json":
			json.NewEncoder(w).Encode(profile{Name: "演示账户（模拟验证）", Premium: false})
		case strings.Contains(r.URL.Path, "/mods/42.json"):
			json.NewEncoder(w).Encode(map[string]any{"mod_id": 42, "game_id": 1303, "available": true, "name": "协议测试条目", "author": "虚构作者", "version": "1.0", "description": "Back up your save before installing.\nRequires SMAPI 4.", "mod_downloads": 176, "endorsement_count": 15})
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	s := &state{Prefs: t.TempDir(), update: func() updateInfo {
		return updates([]release{{Tag: "v0.1.2", Body: "演示更新内容：\n- 优化搜索和安装体验。"}})
	}, token: nonce(), m: demoMod(), n: &api{up.URL, up.Client()}}
	sv := httptest.NewServer(http.HandlerFunc(s.handler))
	defer sv.Close()
	s.host = strings.TrimPrefix(sv.URL, "http://")
	end := make(chan struct{})
	s.shutdown = func() { close(end) }
	if e := os.WriteFile(out, []byte(sv.URL+"/#"+s.token), 0600); e != nil {
		t.Fatal(e)
	}
	select {
	case <-end:
	case <-time.After(8 * time.Minute):
		t.Fatal("preview timeout")
	}
}
