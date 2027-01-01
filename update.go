package main

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const repoRoot = "https://github.com/Mr-Y-LYB/modfolio"
const releaseAPI = "https://api.github.com/repos/Mr-Y-LYB/modfolio/releases?per_page=20"

type release struct {
	Tag   string `json:"tag_name"`
	Body  string `json:"body"`
	Draft bool   `json:"draft"`
	Pre   bool   `json:"prerelease"`
}
type updateInfo struct{ Status, Current, Latest, Notes, Message string }

var stableTag = regexp.MustCompile(`^v?(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func versionParts(s string) (v [3]int, ok bool) {
	m := stableTag.FindStringSubmatch(s)
	if m == nil {
		return v, false
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}
func newer(x, y [3]int) bool {
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func updates(rs []release) updateInfo {
	out := updateInfo{Current: ver, Status: "empty", Message: "暂无稳定版发布记录"}
	best := [3]int{}
	found := false
	for _, r := range rs {
		v, ok := versionParts(r.Tag)
		if !ok || r.Draft || r.Pre {
			continue
		}
		if !found || newer(v, best) {
			found = true
			best = v
			out.Latest = "v" + strconv.Itoa(v[0]) + "." + strconv.Itoa(v[1]) + "." + strconv.Itoa(v[2])
			text := strings.TrimSpace(clean(r.Body))
			a := []rune(text)
			if len(a) > 900 {
				text = string(a[:900]) + "…"
			}
			out.Notes = text
		}
	}
	if !found {
		return out
	}
	current, _ := versionParts(ver)
	if newer(best, current) {
		out.Status = "new"
		out.Message = "发现新版本"
	} else {
		out.Status = "current"
		out.Message = "未发现更高稳定版本"
	}
	return out
}
func checkUpdate(c *http.Client, endpoint string) updateInfo {
	out := updateInfo{Current: ver, Status: "error", Message: "无法确认更新，请稍后重试"}
	r, e := http.NewRequest(http.MethodGet, endpoint, nil)
	if e != nil {
		return out
	}
	// This independent caller never accepts or forwards a Nexus/GitHub key.
	r.Header.Set("Accept", "application/vnd.github+json")
	r.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	r.Header.Set("User-Agent", "Modfolio/"+ver)
	resp, e := c.Do(r)
	if e != nil {
		return out
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotFound:
		out.Status = "private"
		out.Message = "仓库不可公开访问，请登录 GitHub 查看"
		return out
	case http.StatusForbidden, http.StatusUnauthorized, http.StatusTooManyRequests:
		out.Message = "GitHub 暂不可访问或请求受限"
		return out
	case http.StatusOK:
	default:
		return out
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		return out
	}
	var rs []release
	if json.Unmarshal(b, &rs) != nil || rs == nil {
		return out
	}
	return updates(rs)
}
func productionUpdate() updateInfo {
	return checkUpdate(&http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, releaseAPI)
}
