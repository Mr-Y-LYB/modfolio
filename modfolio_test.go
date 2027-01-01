package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestInstallRoundTrip(t *testing.T) {
	b, e := inspect(demoZip())
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	for _, n := range []string{"Stardew Valley.exe", "StardewModdingAPI.exe"} {
		os.WriteFile(filepath.Join(root, n), nil, 0600)
	}
	os.Mkdir(filepath.Join(root, "Mods"), 0700)
	r, e := install(root, b)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = install(root, b); e == nil {
		t.Fatal("must refuse collision")
	}
	target := filepath.Join(root, "Mods", b.ID, "README.txt")
	orig, _ := os.ReadFile(target)
	os.WriteFile(target, []byte("user changed"), 0600)
	if undo(root, r) == nil {
		t.Fatal("must preserve user edits")
	}
	os.WriteFile(target, orig, 0600)
	if e = undo(root, r); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(root, ".modfolio", "withdrawn", r.Stamp, "README.txt")
	if v, e := os.ReadFile(p); e != nil || !bytes.Equal(v, orig) {
		t.Fatal("backup was not preserved")
	}
}
func TestSafeLocalProfile(t *testing.T) {
	if _, e := gameRoot(t.TempDir()); e == nil {
		t.Fatal("wrong game")
	}
	for _, n := range []string{"outside/../data.json", "link\\file.json", "C:/bad.json", "CON.txt", "file. ", ".hidden", "NUL", "/abs"} {
		if safeName(n) {
			t.Fatal("unexpected accept")
		}
	}
	var x bytes.Buffer
	w := zip.NewWriter(&x)
	f, _ := w.Create("manual.pdf")
	f.Write([]byte("manual"))
	w.Close()
	if _, e := inspect(x.Bytes()); e == nil {
		t.Fatal("unsupported format")
	}
}
func TestAuthorNotes(t *testing.T) {
	x := steps("[b]Installation[/b]\nRequires SMAPI 4.2.\nDo not combine with pack B.\nExtract the folder into Mods.")
	if len(x) != 4 || x[1].Label != "检查前置" || x[2].Label != "兼容性提醒" || !strings.Contains(x[1].Text, "4.2") {
		t.Fatal(x)
	}
	if len(steps("Artwork by Jane.")) != 0 {
		t.Fatal("must not invent steps")
	}
}
func TestOfficialURL(t *testing.T) {
	for _, s := range []string{"https://www.nexusmods.com/stardewvalley/mods/12?tab=files", "https://nexusmods.com/stardewvalley/mods/12/"} {
		g, i, e := ref(s)
		if e != nil || g != "stardewvalley" || i != 12 {
			t.Fatal(s)
		}
	}
	if _, _, e := ref("https://other.test/game/mods/1"); e == nil {
		t.Fatal("bad host")
	}
}
func TestNexusContract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apikey") != "fixture-key" || r.Header.Get("Application-Name") != "Modfolio" || r.Header.Get("Application-Version") != ver {
			t.Error("headers")
		}
		switch r.URL.Path {
		case "/v1/users/validate.json":
			fmt.Fprint(w, `{"name":"fixture","is_premium":false}`)
		case "/v1/games/stardewvalley/mods/12.json":
			fmt.Fprint(w, `{"mod_id":12,"contains_adult_content":false,"game_id":1303,"name":"test","author":"author","description":"Requires SMAPI 4.","available":true}`)
		case "/v2/graphql":
			fmt.Fprint(w, `{"data":{"mod":{"downloads":12345}}}`)
		default:
			t.Error("wrong contract")
		}
	}))
	defer srv.Close()
	a := &api{srv.URL, srv.Client()}
	var u profile
	if e := a.read("/v1/users/validate.json", "fixture-key", nil, &u); e != nil || u.Name != "fixture" {
		t.Fatal("validate")
	}
	m, e := a.load("https://www.nexusmods.com/stardewvalley/mods/12", "fixture-key")
	if e != nil || m.Downloads == nil || *m.Downloads != 12345 || len(m.Steps) != 1 || m.Endorsements != nil {
		t.Fatal(e, m)
	}
}
func TestDenialAndUnknown(t *testing.T) {
	for _, code := range []int{401, 403, 404, 429} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		a := &api{srv.URL, srv.Client()}
		var v any
		e := a.read("/v1/users/validate.json", "synthetic", nil, &v)
		srv.Close()
		if e == nil || !strings.Contains(e.Error(), strconv.Itoa(code)) {
			t.Fatal(code)
		}
	}
}
func TestTicketBinding(t *testing.T) {
	m := mod{Game: "stardewvalley", ModID: 12}
	base := "nxm://stardewvalley/mods/12/files/9"
	if _, e := ticket(base, m, profile{}); e == nil {
		t.Fatal("missing ticket")
	}
	if _, e := ticket(base+"?key=test&expires=1", m, profile{}); e == nil {
		t.Fatal("expired")
	}
	if _, e := ticket(base+"?key=test&expires="+strconv.FormatInt(time.Now().Unix()+900, 10), m, profile{}); e != nil {
		t.Fatal(e)
	}
	if _, e := ticket("nxm://other/mods/12/files/9", m, profile{Premium: true}); e == nil {
		t.Fatal("wrong game")
	}
	for _, s := range []string{"http://files.nexusmods.com/file", "https://elsewhere.test/file", "https://files.nexusmods.com.bad.test/"} {
		u, _ := url.Parse(s)
		if trustedCDN(u) {
			t.Fatal("bad CDN")
		}
	}
}
func TestLoopbackBoundary(t *testing.T) {
	s := &state{host: "127.0.0.1:12345", token: "fixture", m: demoMod()}
	for _, opt := range []struct {
		host, origin, token string
		code                int
	}{{s.host, "http://" + s.host, s.token, 200}, {s.host, "https://elsewhere.test", s.token, 403}, {s.host, "http://" + s.host, "", 403}, {"elsewhere.test", "http://" + s.host, s.token, 403}} {
		r := httptest.NewRequest("POST", "http://"+s.host+"/api/state", nil)
		r.Host = opt.host
		r.Header.Set("Origin", opt.origin)
		r.Header.Set("X-Modfolio-Session", opt.token)
		w := httptest.NewRecorder()
		s.handler(w, r)
		if w.Result().StatusCode != opt.code {
			t.Fatal(opt, w.Code)
		}
	}
}
func TestTransferLab(t *testing.T) {
	if os.Getenv("MODFOLIO_BENCH") != "1" {
		t.Skip("set MODFOLIO_BENCH=1 for 3 samples per profile")
	}
	var rows []map[string]any
	block := make([]byte, 64_000)
	for _, cap := range []int{1_500_000, 3_000_000, 0} {
		for trial := 1; trial <= 3; trial++ {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "8000000")
				t0 := time.Now()
				for i := 1; i <= 125; i++ {
					if cap > 0 {
						time.Sleep(time.Until(t0.Add(time.Duration(float64(i*len(block)) / float64(cap) * 1e9))))
					}
					w.Write(block)
				}
			}))
			t0 := time.Now()
			res, e := srv.Client().Get(srv.URL)
			if e != nil {
				t.Fatal(e)
			}
			m, e := measure(res.Body, t0)
			io.Copy(io.Discard, res.Body)
			res.Body.Close()
			srv.Close()
			if e != nil || m.Bytes != 8_000_000 {
				t.Fatalf("measurement %v %v", m, e)
			}
			rows = append(rows, map[string]any{"limit_Bps": cap, "trial": trial, "measurement": m})
			t.Logf("loopback limit=%d, trial=%d: %.3f MB/s", cap, trial, m.MBps)
		}
	}
	b, _ := json.MarshalIndent(rows, "", "  ")
	if path := os.Getenv("MODFOLIO_BENCH_OUT"); path != "" {
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}

func TestDiscoveryAndCollections(t *testing.T) {
	d := t.TempDir()
	if _, e := setGame(d, "stardewvalley", "星露谷", false); e != nil {
		t.Fatal(e)
	}
	if g := readGames(d); len(g) != 1 || g[0].Name != "星露谷" {
		t.Fatal("did not persist")
	}
	if _, e := setGame(d, "stardewvalley", "", true); e != nil || len(readGames(d)) != 0 {
		t.Fatal("did not remove")
	}
	if demoFound("Moonleaf", "stardewvalley").Total != 1 || demoFound("Moonleaf", "astroneer").Total != 0 {
		t.Fatal("demo filtering")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/graphql" || r.Header.Get("Application-Name") != "Modfolio" {
			t.Error("contract")
		}
		var j map[string]any
		json.NewDecoder(r.Body).Decode(&j)
		data, _ := json.Marshal(j["variables"])
		for _, v := range []string{"Moonleaf", "WILDCARD", "stardewvalley", "EQUALS", "\"adultContent\":[{\"op\":\"EQUALS\",\"value\":false}]", "\"op\":\"AND\""} {
			if !strings.Contains(string(data), v) {
				t.Error(v)
			}
		}
		fmt.Fprint(w, `{"data":{"mods":{"totalCount":1,"nodes":[{"modId":42,"adultContent":false,"name":"Moonleaf","pictureUrl":"https://staticdelivery.nexusmods.com/a.jpg","game":{"domainName":"stardewvalley","name":"Stardew Valley"}}]}}}`)
	}))
	defer srv.Close()
	a := api{srv.URL, srv.Client()}
	x, e := a.search("Moonleaf", "stardewvalley", 0, "fixture")
	if e != nil || x.Total != 1 || len(x.Nodes) != 1 || !strings.HasSuffix(x.Nodes[0].URL, "/mods/42") || x.Nodes[0].Picture == "" {
		t.Fatal(e, x)
	}
	if goodImage("https://unrelated.test/foo") != "" || profileLink("javascript:noop") != "" {
		t.Fatal("untrusted media/profile")
	}
}

func TestReleaseCheck(t *testing.T) {
	for _, x := range []struct {
		status             int
		body, want, latest string
	}{
		{200, `[{"tag_name":"v0.2.0-beta","prerelease":true},{"tag_name":"v3.0.0","draft":true},{"tag_name":"v0.1.9"},{"tag_name":"v0.1.10","body":"- 优化"}]`, "new", "v0.2.0-beta"},
		{200, `[{"tag_name":"v0.1.1"}]`, "current", "v0.1.1"},
		{200, `[{"tag_name":"v0.1.1-rc.1"},{"tag_name":"not a version"}]`, "current", "v0.1.1-rc.1"},
		{200, `[]`, "empty", ""},
		{200, `{"unexpected":true}`, "error", ""},
		{404, `{"message":"Not Found"}`, "private", ""},
		{401, `{}`, "error", ""}, {403, `{}`, "error", ""}, {429, `{}`, "error", ""}, {500, `{}`, "error", ""},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" || r.Header.Get("apikey") != "" || r.Method != "GET" {
				t.Error("credential or method")
			}
			if r.Header.Get("User-Agent") != "Modfolio/"+ver {
				t.Error("version header")
			}
			w.WriteHeader(x.status)
			fmt.Fprint(w, x.body)
		}))
		got := checkUpdate(s.Client(), s.URL)
		s.Close()
		if got.Status != x.want || got.Latest != x.latest {
			t.Fatalf("case %v got %+v", x, got)
		}
	}
	c := &http.Client{Timeout: 20 * time.Millisecond}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(60 * time.Millisecond) }))
	defer s.Close()
	if a := checkUpdate(c, s.URL); a.Status != "error" {
		t.Fatal("expected timeout")
	}
}

func TestPendingRequestsCancel(t *testing.T) {
	started := make(chan struct{})
	ended := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(ended)
		case <-time.After(4 * time.Second):
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	a := api{srv.URL, srv.Client()}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { var p profile; done <- a.readContext(ctx, "/validate", "fixture", nil, &p) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("not started")
	}
	cancel()
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("unexpected success")
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation too slow")
	}
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("upstream context was not canceled")
	}
}

func TestPreviewReleaseChannels(t *testing.T) {
	rs := []release{{Tag: "docs-only", Pre: true}, {Tag: "v0.1.4-preview.2", Pre: true}, {Tag: "v0.1.4-preview.10", Pre: true}, {Tag: "v0.9.0-preview.01", Pre: true}, {Tag: "v0.2.0", Draft: true}, {Tag: "v0.1.3"}, {Tag: "v0.1.5-rc.1", Draft: true}}
	a := updatesFor(rs, "0.1.3", true)
	if a.Status != "new" || a.Latest != "v0.1.4-preview.10" || a.Channel != "preview" {
		t.Fatalf("%+v", a)
	}
	a = updatesFor(rs, "0.1.3", false)
	if a.Status != "current" || a.Latest != "v0.1.3" || a.Channel != "stable" {
		t.Fatalf("%+v", a)
	}
	a = updatesFor([]release{{Tag: "v0.1.4", Pre: true}}, "0.1.3", true)
	if a.Status != "new" || a.Channel != "preview" {
		t.Fatalf("%+v", a)
	}
	a = updatesFor([]release{{Tag: "v0.1.3", Pre: true}}, "0.1.3", true)
	if a.Status != "current" {
		t.Fatalf("%+v", a)
	}
}

func TestAgeFiltering(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/graphql" {
			fmt.Fprint(w, `{"data":{"mods":{"totalCount":3,"nodes":[{"modId":1,"name":"Allowed","adultContent":false,"game":{"domainName":"stardewvalley","name":"Stardew Valley"}},{"modId":2,"name":"Restricted","adultContent":true,"pictureUrl":"https://staticdelivery.nexusmods.com/hidden.jpg","game":{"domainName":"stardewvalley","name":"Stardew Valley"}},{"modId":3,"name":"Unknown","pictureUrl":"https://staticdelivery.nexusmods.com/unknown.jpg","game":{"domainName":"stardewvalley","name":"Stardew Valley"}}]}}}`)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/1.json") {
			fmt.Fprint(w, `{"mod_id":1,"name":"Allowed","contains_adult_content":false}`)
		} else if strings.HasSuffix(r.URL.Path, "/2.json") {
			fmt.Fprint(w, `{"mod_id":2,"name":"Restricted","contains_adult_content":true,"description":"blocked marker"}`)
		} else {
			fmt.Fprint(w, `{"mod_id":3,"name":"Unknown","description":"unknown marker"}`)
		}
	}))
	defer srv.Close()
	a := api{srv.URL, srv.Client()}
	f, e := a.search("testing", "", 0, "fixture")
	if e != nil || !f.Filtered || len(f.Nodes) != 1 || f.Nodes[0].Name != "Allowed" {
		t.Fatalf("%+v %v", f, e)
	}
	for _, n := range []int{1, 2, 3} {
		m, e := a.load(fmt.Sprintf("https://www.nexusmods.com/stardewvalley/mods/%d", n), "fixture")
		if n == 1 && (e != nil || m.Name != "Allowed") {
			t.Fatal(e, m)
		}
		if n > 1 && (e == nil || m.Name != "" || m.Description != "" || m.Picture != "") {
			t.Fatal("restricted content returned")
		}
	}
}
