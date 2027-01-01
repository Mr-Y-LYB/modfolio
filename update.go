package main

import (
	"context"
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
type updateInfo struct{ Status, Current, Latest, Notes, Message, Channel string }

// This distribution is for individual/invited testers only. Production builds must opt out.
const previewUpdates = true

var semverTag = regexp.MustCompile(`^v?(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
var numericID = regexp.MustCompile(`^[0-9]+$`)

type semver struct {
	base [3]int
	pre  []string
	name string
}

func parseVersion(s string) (v semver, ok bool) {
	if len(s) > 100 {
		return v, false
	}
	m := semverTag.FindStringSubmatch(s)
	if m == nil {
		return v, false
	}
	for i := range v.base {
		v.base[i], _ = strconv.Atoi(m[i+1])
	}
	v.name = "v" + m[1] + "." + m[2] + "." + m[3]
	if m[4] != "" {
		v.pre = strings.Split(m[4], ".")
		for _, x := range v.pre {
			if numericID.MatchString(x) && len(x) > 1 && x[0] == '0' {
				return v, false
			}
		}
		v.name += "-" + m[4]
	}
	return v, true
}
func newer(x, y semver) bool {
	for i := range x.base {
		if x.base[i] != y.base[i] {
			return x.base[i] > y.base[i]
		}
	}
	if len(x.pre) == 0 {
		return len(y.pre) > 0
	}
	if len(y.pre) == 0 {
		return false
	}
	for i := 0; i < len(x.pre) && i < len(y.pre); i++ {
		a, b := x.pre[i], y.pre[i]
		if a == b {
			continue
		}
		na, nb := numericID.MatchString(a), numericID.MatchString(b)
		if na && nb {
			if len(a) != len(b) {
				return len(a) > len(b)
			}
			return a > b
		}
		if na != nb {
			return !na
		}
		return a > b
	}
	return len(x.pre) > len(y.pre)
}
func updatesFor(rs []release, current string, allowPreview bool) updateInfo {
	out := updateInfo{Current: current, Status: "empty", Message: "暂无稳定版发布记录"}
	if allowPreview {
		out.Message = "暂无可用的开发预览或稳定版发布记录"
	}
	var best semver
	found := false
	for _, r := range rs {
		v, ok := parseVersion(r.Tag)
		if !ok || r.Draft {
			continue
		}
		preview := r.Pre || len(v.pre) > 0
		if preview && !allowPreview {
			continue
		}
		if !found || newer(v, best) {
			found = true
			best = v
			out.Latest = v.name
			out.Channel = "stable"
			if preview {
				out.Channel = "preview"
			}
			text := strings.TrimSpace(clean(r.Body))
			a := []rune(text)
			if len(a) > 900 {
				text = string(a[:900]) + "…"
			}
			out.Notes = text
		} else if !newer(best, v) && out.Channel == "preview" && !preview {
			out.Channel = "stable"
			out.Notes = strings.TrimSpace(clean(r.Body))
			a := []rune(out.Notes)
			if len(a) > 900 {
				out.Notes = string(a[:900]) + "…"
			}
		}
	}
	if !found {
		return out
	}
	cur, ok := parseVersion(current)
	if !ok {
		return updateInfo{Current: current, Status: "error", Message: "无法识别当前版本"}
	}
	if newer(best, cur) {
		out.Status = "new"
		out.Message = "发现新版本"
	} else {
		out.Status = "current"
		out.Message = "未发现更高稳定版本"
		if allowPreview {
			out.Message = "未发现更高版本"
		}
	}
	return out
}
func updates(rs []release) updateInfo { return updatesFor(rs, ver, previewUpdates) }
func checkUpdate(c *http.Client, endpoint string) updateInfo {
	return checkUpdateContext(context.Background(), c, endpoint)
}
func checkUpdateContext(ctx context.Context, c *http.Client, endpoint string) updateInfo {
	out := updateInfo{Current: ver, Status: "error", Message: "无法确认更新，请稍后重试"}
	r, e := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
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
func productionUpdate() updateInfo { return productionUpdateContext(context.Background()) }
func productionUpdateContext(ctx context.Context) updateInfo {
	return checkUpdateContext(ctx, &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, releaseAPI)
}
