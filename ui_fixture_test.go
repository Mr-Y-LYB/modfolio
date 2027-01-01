package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

type scene struct {
	ID                                  int
	Name, Author, Game, Domain, Summary string
	Downloads                           int64
}

var scenes = []scene{
	{42, "月叶温室", "Maple Studio", "星露谷物语", "stardewvalley", "温室环境与室内光照配色调整。", 12840},
	{43, "河谷晨光", "Juniper", "星露谷物语", "stardewvalley", "更柔和的河岸植被和水面颜色。", 1687},
	{44, "北境雪线", "Stone & Pine", "上古卷轴 V：天际特别版", "skyrimspecialedition", "雪山远景与环境纹理。", 24612},
	{45, "城市雨夜", "Silver Circuit", "赛博朋克 2077", "cyberpunk2077", "夜间雨雾与霓虹反射调整。", 5302},
	{46, "暖色矿洞", "Copper Lane", "星露谷物语", "stardewvalley", "洞穴环境的照明配色更柔和。", 2460},
	{47, "落日原野", "Atlas Forge", "上古卷轴 V：天际特别版", "skyrimspecialedition", "日落天气和远景氛围。", 9138},
}

func delay(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
func fixturePicture(n int) string {
	return fmt.Sprintf("https://staticdelivery.nexusmods.com/modfolio-fixtures/%d.svg", n)
}

// Deliberately synthetic game data and delayed external responses. No real account/data.
func TestPreviewHarness(t *testing.T) {
	out := os.Getenv("MODFOLIO_UI_READY")
	if out == "" {
		t.Skip("manual browser test only")
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !delay(r.Context(), 1800*time.Millisecond) {
			return
		}
		if r.Header.Get("apikey") != "only-a-test-fixture" {
			http.Error(w, "denied", 401)
			return
		}
		switch {
		case r.URL.Path == "/v2/graphql":
			var request struct {
				Variables struct {
					F struct{ Name, GameDomainName []struct{ Value string } }
					O int
				}
			}
			json.NewDecoder(r.Body).Decode(&request)
			q, g := "", ""
			if len(request.Variables.F.Name) > 0 {
				q = request.Variables.F.Name[0].Value
			}
			if len(request.Variables.F.GameDomainName) > 0 {
				g = request.Variables.F.GameDomainName[0].Value
			}
			if q == "长任务" {
				if !delay(r.Context(), 4600*time.Millisecond) {
					return
				}
				q = "环境"
			}
			if q == "故障模拟" {
				http.Error(w, "simulated service error", 503)
				return
			}
			list := []any{}
			for _, m := range scenes {
				if g != "" && g != m.Domain {
					continue
				}
				if q != "环境" && !strings.Contains(m.Name, q) {
					continue
				}
				list = append(list, map[string]any{"modId": m.ID, "adultContent": false, "name": m.Name, "author": m.Author, "downloads": m.Downloads, "summary": m.Summary, "pictureUrl": fixturePicture(m.ID), "game": map[string]any{"domainName": m.Domain, "name": m.Game}})
			}
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"mods": map[string]any{"nodes": list, "totalCount": len(list)}}})
		case r.URL.Path == "/v1/users/validate.json":
			json.NewEncoder(w).Encode(profile{Name: "演示账户", Premium: false})
		case strings.Contains(r.URL.Path, "/mods/"):
			idstr := strings.TrimSuffix(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:], ".json")
			id, _ := strconv.Atoi(idstr)
			for _, m := range scenes {
				if m.ID == id {
					json.NewEncoder(w).Encode(map[string]any{"mod_id": m.ID, "contains_adult_content": false, "game_id": 1303, "available": true, "name": m.Name, "author": m.Author, "version": "1.2.0", "summary": m.Summary, "description": "Requires SMAPI and Content Patcher.\nBack up your save before installing.\nExtract the Moonleaf folder into Stardew Valley/Mods.\nLaunch the game through SMAPI.\nDo not combine this pack with another greenhouse recolor.", "picture_url": fixturePicture(m.ID), "mod_downloads": m.Downloads, "endorsement_count": 386})
					return
				}
			}
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	prefs := t.TempDir()
	if p := os.Getenv("MODFOLIO_UI_PREFS"); p != "" {
		prefs = p
	}
	if os.Getenv("MODFOLIO_UI_SKIP_TOUR") == "1" {
		if e := finishTour(prefs); e != nil {
			t.Fatal(e)
		}
	}
	saveGames(prefs, []game{{"stardewvalley", "星露谷物语"}, {"skyrimspecialedition", "天际特别版"}, {"cyberpunk2077", "赛博朋克 2077"}})
	s := &state{Prefs: prefs, preview: true, update: func(ctx context.Context) updateInfo {
		if !delay(ctx, 1400*time.Millisecond) {
			return updateInfo{Status: "error", Message: "已取消"}
		}
		return updates([]release{{Tag: "v0.1.4-preview.1", Pre: true, Body: "演示更新内容：\n- 优化搜索和安装体验。"}})
	}, token: nonce(), m: demoMod(), n: &api{up.URL, up.Client()}}
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/sample" && !delay(r.Context(), 800*time.Millisecond) {
			return
		}
		s.handler(w, r)
	}))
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
