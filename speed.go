package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var nx = regexp.MustCompile(`^/mods/([1-9][0-9]{0,8})/files/([1-9][0-9]{0,9})$`)

func ticket(raw string, m mod, p profile) (string, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "nxm" || u.Host != m.Game || u.User != nil {
		return "", errors.New("请提供该模组在官网签发的 nxm 下载链接")
	}
	a := nx.FindStringSubmatch(u.EscapedPath())
	if a == nil || a[1] != strconv.Itoa(m.ModID) {
		return "", errors.New("文件与当前模组不匹配")
	}
	q := u.Query()
	k, x := q.Get("key"), q.Get("expires")
	if !p.Premium && (k == "" || x == "") {
		return "", errors.New("普通用户需从官网手动取得带 key 与 expires 的下载票据")
	}
	out := url.Values{}
	if k != "" || x != "" {
		stamp, er := strconv.ParseInt(x, 10, 64)
		if er != nil || stamp <= time.Now().Unix() || len(k) > 1200 {
			return "", errors.New("官网票据失效，请返回文件页重新取得")
		}
		out.Set("key", k)
		out.Set("expires", x)
	}
	return fmt.Sprintf("/v1/games/%s/mods/%s/files/%s/download_link.json?", m.Game, a[1], a[2]) + out.Encode(), nil
}
func trustedCDN(u *url.URL) bool {
	h := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && u.User == nil && u.Port() == "" && (strings.HasSuffix(h, ".nexusmods.com") || strings.HasSuffix(h, ".nexus-cdn.com"))
}

type measurement struct {
	Bytes         int64
	Seconds, MBps float64
}

func measure(r io.Reader, start time.Time) (measurement, error) {
	n, e := io.Copy(io.Discard, io.LimitReader(r, 8_000_000))
	sec := time.Since(start).Seconds()
	if e != nil || n <= 0 || sec <= 0 {
		return measurement{}, errors.New("传输中断，没有可报告的结果")
	}
	return measurement{n, sec, float64(n) / 1e6 / sec}, nil
}
func (a *api) speed(raw, key string, m mod, p profile) (measurement, error) {
	return a.speedContext(context.Background(), raw, key, m, p)
}
func (a *api) speedContext(ctx context.Context, raw, key string, m mod, p profile) (measurement, error) {
	path, e := ticket(raw, m, p)
	if e != nil {
		return measurement{}, e
	}
	var links []struct{ URI string }
	if e = a.readContext(ctx, path, key, nil, &links); e != nil {
		return measurement{}, e
	}
	var u *url.URL
	for _, l := range links {
		x, e := url.Parse(l.URI)
		if e == nil && trustedCDN(x) {
			u = x
			break
		}
	}
	if u == nil {
		return measurement{}, errors.New("未找到当前支持的官方 CDN，不请求其他镜像")
	}
	client := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(r *http.Request, v []*http.Request) error {
		if len(v) > 4 || !trustedCDN(r.URL) {
			return errors.New("非官方镜像或过多跳转")
		}
		return nil
	}}
	r, _ := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	r.Header.Set("Range", "bytes=0-7999999")
	r.Header.Set("Accept-Encoding", "identity")
	start := time.Now()
	resp, e := client.Do(r)
	if e != nil {
		return measurement{}, errors.New("官方文件节点连接失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return measurement{}, fmt.Errorf("文件节点 HTTP %d", resp.StatusCode)
	}
	typ := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(typ, "text/") || strings.Contains(typ, "json") {
		return measurement{}, errors.New("节点没有返回文件内容")
	}
	return measure(resp.Body, start)
}
