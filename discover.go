package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var domainRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type game struct {
	Domain string `json:"domainName"`
	Name   string `json:"name"`
}
type hit struct {
	ModID     int    `json:"modId"`
	Name      string `json:"name"`
	Author    string `json:"author"`
	Summary   string `json:"summary"`
	Game      game   `json:"game"`
	Downloads *int64 `json:"downloads"`
	Picture   string `json:"pictureUrl"`
	URL       string `json:"url"`
	Adult     *bool  `json:"adultContent,omitempty"`
}
type found struct {
	Nodes    []hit `json:"nodes"`
	Total    int   `json:"totalCount"`
	Demo     bool  `json:"demo"`
	Filtered bool  `json:"filtered,omitempty"`
}

func goodImage(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Port() != "" || u.User != nil {
		return ""
	}
	switch u.Host {
	case "staticdelivery.nexusmods.com", "images.nexusmods.com", "mods.nexusmods.com":
		return u.String()
	}
	return ""
}
func profileLink(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Host != "www.nexusmods.com" || u.User != nil {
		return ""
	}
	if !regexp.MustCompile(`^/(?:users|profile)/[a-zA-Z0-9_.-]+/?$`).MatchString(u.EscapedPath()) {
		return ""
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}
func (a *api) search(q, g string, offset int, key string) (found, error) {
	return a.searchContext(context.Background(), q, g, offset, key)
}
func (a *api) searchContext(ctx context.Context, q, g string, offset int, key string) (found, error) {
	q = strings.TrimSpace(q)
	if len([]rune(q)) < 2 || len([]rune(q)) > 80 || g != "" && !domainRe.MatchString(g) || offset < 0 || offset > 1000 {
		return found{}, errors.New("关键词需 2–80 字符；游戏分区和页码须有效")
	}
	filter := map[string]any{"op": "AND", "name": []any{map[string]any{"value": q, "op": "WILDCARD"}}, "adultContent": []any{map[string]any{"value": false, "op": "EQUALS"}}}
	if g != "" {
		filter["gameDomainName"] = []any{map[string]any{"value": g, "op": "EQUALS"}}
		filter["op"] = "AND"
	}
	var ans struct {
		Data   struct{ Mods found }
		Errors []any
	}
	payload := map[string]any{"query": "query Search($f:ModsFilter,$o:Int!){mods(filter:$f,offset:$o,count:12){totalCount nodes{modId name author summary downloads pictureUrl adultContent game{domainName name}}}}", "variables": map[string]any{"f": filter, "o": offset}}
	if e := a.readContext(ctx, "/v2/graphql", key, payload, &ans); e != nil {
		return found{}, e
	}
	if len(ans.Errors) > 0 {
		return found{}, errors.New("官方搜索接口未能处理请求；可前往官网搜索")
	}
	out := ans.Data.Mods
	out.Nodes = []hit{}
	for _, n := range ans.Data.Mods.Nodes {
		if n.Adult == nil || *n.Adult {
			out.Filtered = true
			continue
		}
		if n.ModID < 1 || !domainRe.MatchString(n.Game.Domain) || n.Name == "" {
			continue
		}
		n.URL = fmt.Sprintf("https://www.nexusmods.com/%s/mods/%d", n.Game.Domain, n.ModID)
		n.Summary = clean(n.Summary)
		n.Picture = goodImage(n.Picture)
		out.Nodes = append(out.Nodes, n)
	}
	return out, nil
}
func demoFound(q, g string) found {
	r := found{Nodes: []hit{}, Demo: true}
	for _, d := range []hit{{1, "月叶温室 · Moonleaf Greenhouse", "Modfolio演示工作室", "星露谷原创演示条目", game{"stardewvalley", "星露谷物语"}, nil, "", "demo:moonleaf", nil}} {
		if (g == "" || g == d.Game.Domain) && strings.Contains(strings.ToLower(d.Name+" "+d.Summary), strings.ToLower(strings.TrimSpace(q))) {
			r.Nodes = append(r.Nodes, d)
		}
	}
	r.Total = len(r.Nodes)
	return r
}
func prefsDir() (string, error) {
	d, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(d, "Modfolio"), nil
}
func readGames(d string) []game {
	if d == "" {
		return []game{}
	}
	x, e := os.ReadFile(filepath.Join(d, "games.json"))
	var gs []game
	if e != nil || len(x) > 32768 || json.Unmarshal(x, &gs) != nil {
		return []game{}
	}
	return gs
}
func saveGames(d string, gs []game) error {
	if d == "" {
		return errors.New("本机配置目录不可用")
	}
	if e := os.MkdirAll(d, 0700); e != nil {
		return e
	}
	b, e := json.Marshal(gs)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(d, ".games-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	cl := f.Close()
	if e != nil || cl != nil {
		return errors.New("收藏未写入")
	}
	return os.Rename(f.Name(), filepath.Join(d, "games.json"))
}
func setGame(d, domain, name string, remove bool) ([]game, error) {
	domain = strings.ToLower(strings.TrimSpace(domain))
	name = strings.TrimSpace(name)
	if !domainRe.MatchString(domain) || len([]rune(name)) > 50 {
		return nil, errors.New("请输入有效的 Nexus 游戏分区简称，例如 stardewvalley")
	}
	if name == "" {
		name = domain
	}
	old := readGames(d)
	n := []game{}
	for _, g := range old {
		if g.Domain != domain {
			n = append(n, g)
		}
	}
	if !remove {
		n = append(n, game{domain, name})
	}
	if len(n) > 40 {
		return nil, errors.New("最多收藏 40 个分区")
	}
	if e := saveGames(d, n); e != nil {
		return nil, e
	}
	return n, nil
}
