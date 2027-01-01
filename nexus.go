package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const ver = "0.1.3"

type profile struct {
	Name    string `json:"name"`
	Premium bool   `json:"is_premium"`
}
type mod struct {
	Name, Author, Version, Summary, Description, URL, Game, Notice, Picture, UploaderProfile string
	Downloads, Endorsements                                                                  *int64
	Steps                                                                                    []step
	Demo                                                                                     bool
	ModID, GameID                                                                            int
}
type step struct{ Label, Text string }
type api struct {
	base string
	c    *http.Client
}

func newAPI() *api {
	return &api{"https://api.nexusmods.com", &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (a *api) read(path, key string, body any, out any) error {
	return a.readContext(context.Background(), path, key, body, out)
}
func (a *api) readContext(ctx context.Context, path, key string, body any, out any) error {
	var b io.Reader
	method := "GET"
	if body != nil {
		v, e := json.Marshal(body)
		if e != nil {
			return e
		}
		b = bytes.NewReader(v)
		method = "POST"
	}
	r, e := http.NewRequestWithContext(ctx, method, a.base+path, b)
	if e != nil {
		return e
	}
	r.Header.Set("apikey", key)
	r.Header.Set("Application-Name", "Modfolio")
	r.Header.Set("Application-Version", ver)
	r.Header.Set("User-Agent", "Modfolio/"+ver)
	r.Header.Set("Accept", "application/json")
	if b != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	res, e := a.c.Do(r)
	if e != nil {
		return errors.New("未能连接官方 API，请稍后重试")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		m := map[int]string{401: "密钥无效或已撤销，请重新验证", 403: "当前账户没有访问权限", 404: "此条目不可访问或已下架", 429: "达到官方速率限制，请稍后手动重试", 451: "内容受年龄或地区限制，请遵守 Nexus 官方设置"}[res.StatusCode]
		return fmt.Errorf("官方 API %d：%s", res.StatusCode, m)
	}
	v, e := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if e != nil || json.Unmarshal(v, out) != nil {
		return errors.New("官方响应格式异常")
	}
	return nil
}

var modPath = regexp.MustCompile(`^/([a-z0-9][a-z0-9_-]{0,63})/mods/([1-9][0-9]{0,8})/?$`)

func ref(raw string) (string, int, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e == nil && u.Scheme == "https" && (u.Host == "www.nexusmods.com" || u.Host == "nexusmods.com") && u.User == nil {
		m := modPath.FindStringSubmatch(u.EscapedPath())
		if m != nil {
			i, _ := strconv.Atoi(m[2])
			return m[1], i, nil
		}
	}
	return "", 0, errors.New("请粘贴 https://www.nexusmods.com/游戏名/mods/编号 格式的官方模组链接")
}

var breaks = regexp.MustCompile(`(?i)<(?:br\s*/?|/p|/li|/div|/h[1-6])>|\[/(?:list|h[1-6])\]|\[\*\]`)
var tags = regexp.MustCompile(`<[^<>]{1,600}>|\[/?(?i:b|i|u|s|size|color|url|list|center|left|right|font|h[1-6]|quote|img)(?:=[^\]\r\n]{1,500})?\]`)

func clean(s string) string {
	return strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(breaks.ReplaceAllString(s, "\n"), "")))
}
func steps(desc string) []step {
	out := []step{}
	var seen = map[string]bool{}
	for _, line := range strings.Split(clean(desc), "\n") {
		line = strings.TrimSpace(line)
		if len([]rune(line)) < 5 || seen[line] {
			continue
		}
		l := strings.ToLower(line)
		label := ""
		for _, r := range []struct {
			k []string
			n string
		}{{[]string{"back up", "backup", "备份"}, "先备份"}, {[]string{"warning", "do not", "don't", "incompatible", "not compatible", "注意", "不兼容", "不要", "conflict"}, "兼容性提醒"}, {[]string{"require", "prerequisite", "requires", "需要", "前置", "depend"}, "检查前置"}, {[]string{"extract", "unzip", "unpack", "解压"}, "解压与目录"}, {[]string{"copy", "复制", "place ", "move ", "放入"}, "放置文件"}, {[]string{"enable", "launch", "启动", "启用"}, "启用与验证"}, {[]string{"install", "安装"}, "安装步骤"}} {
			for _, k := range r.k {
				if strings.Contains(l, k) {
					label = r.n
					break
				}
			}
			if label != "" {
				break
			}
		}
		if label != "" {
			seen[line] = true
			out = append(out, step{label, line})
			if len(out) == 8 {
				break
			}
		}
	}
	return out
}
func (a *api) load(raw, key string) (mod, error) {
	return a.loadContext(context.Background(), raw, key)
}
func (a *api) loadContext(ctx context.Context, raw, key string) (mod, error) {
	g, i, e := ref(raw)
	if e != nil {
		return mod{}, e
	}
	var d struct {
		Name, Version, Author, Description, Summary string
		Picture                                     string `json:"picture_url"`
		Profile                                     string `json:"uploaded_users_profile_url"`
		Downloads                                   *int64 `json:"mod_downloads"`
		Endorsements                                *int64 `json:"endorsement_count"`
		GameID                                      int    `json:"game_id"`
		ID                                          int    `json:"mod_id"`
		Available                                   *bool  `json:"available"`
		Adult                                       *bool  `json:"contains_adult_content"`
	}
	if e = a.readContext(ctx, fmt.Sprintf("/v1/games/%s/mods/%d.json", g, i), key, nil, &d); e != nil {
		return mod{}, e
	}
	if d.Adult == nil || *d.Adult {
		return mod{}, errors.New("此开发预览仅展示官方明确标记为非成人的内容，当前条目不可展示")
	}
	if d.ID != i || d.Name == "" || (d.Available != nil && !*d.Available) {
		return mod{}, errors.New("此模组不可用，未提供文件或安装步骤")
	}
	m := mod{Name: d.Name, Author: d.Author, Version: d.Version, Description: clean(d.Description), Summary: clean(d.Summary), Downloads: d.Downloads, Endorsements: d.Endorsements, GameID: d.GameID, ModID: i, Game: g, URL: fmt.Sprintf("https://www.nexusmods.com/%s/mods/%d", g, i)}
	m.Picture = goodImage(d.Picture)
	m.UploaderProfile = profileLink(d.Profile)
	m.Steps = steps(d.Description)
	if m.Downloads == nil && d.GameID > 0 {
		var ans struct {
			Data   struct{ Mod struct{ Downloads *int64 } }
			Errors []any
		}
		q := map[string]any{"query": "query Counts($g:ID!,$m:ID!){mod(gameId:$g,modId:$m){downloads}}", "variables": map[string]any{"g": strconv.Itoa(d.GameID), "m": strconv.Itoa(i)}}
		if a.readContext(ctx, "/v2/graphql", key, q, &ans) == nil && len(ans.Errors) == 0 {
			m.Downloads = ans.Data.Mod.Downloads
		}
	}
	if m.Downloads == nil {
		m.Notice = "官方未返回下载量，不以估算代替。"
	}
	return m, nil
}
func demoMod() mod {
	d, e := int64(12840), int64(386)
	desc := "Requires SMAPI and Content Patcher.\nBack up your save before installing.\nExtract the Moonleaf folder into Stardew Valley/Mods.\nLaunch the game through SMAPI.\nDo not combine this pack with another greenhouse recolor."
	return mod{Name: "月叶温室", Author: "Modfolio演示工作室", Version: "1.2.0", Game: "stardewvalley", Summary: "给山谷的温室换上苔绿色窗框与晨雾色玻璃。", Description: desc, Downloads: &d, Endorsements: &e, Steps: steps(desc), Demo: true}
}
