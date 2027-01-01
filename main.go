package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

func nonce() string {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic("system random unavailable")
	}
	return hex.EncodeToString(b)
}

type state struct {
	Prefs   string
	update  func(context.Context) updateInfo
	preview bool
	sync.Mutex
	key               string
	who               profile
	m                 mod
	b                 bundle
	staged            bool
	game, token, host string
	rc                receipt
	n                 *api
	shutdown          func()
	last              time.Time
}

func folder() (string, error) {
	if runtime.GOOS != "windows" {
		return "", errors.New("原生目录选择需要 Windows")
	}
	sys := os.Getenv("SystemRoot")
	if sys == "" {
		sys = `C:\Windows`
	}
	cmd := exec.Command(filepath.Join(sys, `System32\WindowsPowerShell\v1.0\powershell.exe`), "-STA", "-NoProfile", "-NonInteractive", "-Command", `[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.ShowNewFolderButton=$false; $d.Description='Select your Stardew Valley game folder (containing Mods)'; if ($d.ShowDialog() -eq 'OK') { [Console]::Write($d.SelectedPath) }`)
	o, e := cmd.Output()
	if e != nil {
		return "", errors.New("目录选择器未打开")
	}
	return strings.TrimSpace(string(o)), nil
}
func (s *state) handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; connect-src 'self'; img-src 'self' data: https://staticdelivery.nexusmods.com https://images.nexusmods.com https://mods.nexusmods.com; object-src 'none'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
	if r.Host != s.host {
		http.Error(w, "host", 403)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		if r.Method != "GET" {
			http.Error(w, "method", 405)
			return
		}
		v, _ := fs.Sub(assets, "web")
		http.FileServer(http.FS(v)).ServeHTTP(w, r)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+s.host || r.Header.Get("X-Modfolio-Session") != s.token {
		http.Error(w, "session", 403)
		return
	}
	if r.URL.Path == "/api/update" {
		s.Lock()
		s.last = time.Now()
		s.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		check := s.update
		if check == nil {
			check = productionUpdateContext
		}
		json.NewEncoder(w).Encode(map[string]any{"data": check(r.Context())})
		return
	}
	s.Lock()
	defer s.Unlock()
	s.last = time.Now()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	str := func() (string, error) {
		var d struct{ Value string }
		e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&d)
		return strings.TrimSpace(d.Value), e
	}
	var data any
	var e error
	switch strings.TrimPrefix(r.URL.Path, "/api/") {
	case "tour-seen":
		e = finishTour(s.Prefs)
		data = e == nil
	case "games":
		data = readGames(s.Prefs)
	case "fav":
		var v struct {
			Domain, Name string
			Remove       bool
		}
		e = json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&v)
		if e == nil {
			data, e = setGame(s.Prefs, v.Domain, v.Name, v.Remove)
		}
	case "search":
		var v struct {
			Query, Domain string
			Offset        int
		}
		e = json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&v)
		if e == nil {
			if s.key == "" {
				data = demoFound(v.Query, v.Domain)
			} else {
				data, e = s.n.searchContext(r.Context(), v.Query, v.Domain, v.Offset, s.key)
			}
		}
	case "ping":
		data = true
	case "state":
		data = map[string]any{"version": ver, "preview": s.preview, "mod": s.m, "user": s.who, "game": s.game, "installed": s.rc.ID, "tourSeen": tourSeen(s.Prefs)}
	case "auth":
		var k string
		k, e = str()
		if e == nil {
			if k == "" || len(k) > 4096 || strings.ContainsAny(k, "\r\n") {
				e = errors.New("请输入有效的个人测试密钥")
			} else {
				var p profile
				e = s.n.readContext(r.Context(), "/v1/users/validate.json", k, nil, &p)
				if e == nil && p.Name == "" {
					e = errors.New("未收到有效账户")
				}
				if e == nil && r.Context().Err() == nil {
					s.key = k
					s.who = p
					s.m = demoMod()
					data = p
				}
			}
		}
	case "logout":
		s.key = ""
		s.who = profile{}
		s.m = demoMod()
		data = true
	case "load":
		var q string
		q, e = str()
		if e == nil && s.key == "" {
			e = errors.New("请先连接 Nexus 测试账户")
		}
		if e == nil {
			var m mod
			m, e = s.n.loadContext(r.Context(), q, s.key)
			if e == nil && r.Context().Err() == nil {
				s.m = m
				data = m
			}
		}
	case "demo":
		s.m = demoMod()
		data = s.m
	case "preview", "sample":
		s.staged = false
		var b []byte
		if strings.HasSuffix(r.URL.Path, "sample") {
			b = demoZip()
		} else {
			b, e = io.ReadAll(http.MaxBytesReader(w, r.Body, zipCap))
		}
		if e == nil {
			s.b, e = inspect(b)
			if e == nil {
				s.staged = true
				data = s.b.view()
			}
		}
	case "folder":
		var dir string
		dir, e = folder()
		if e == nil && dir != "" {
			var v *os.Root
			v, e = gameRoot(dir)
			if e == nil {
				v.Close()
				s.game = dir
				s.rc = receipt{}
				data = dir
			}
		} else if e == nil {
			e = errors.New("已取消选择")
		}
	case "install":
		if !s.staged || s.game == "" {
			e = errors.New("请先预检 ZIP 并选择已配置前置的游戏目录")
		} else {
			var rc receipt
			rc, e = install(s.game, s.b)
			if e == nil {
				s.rc = rc
				s.staged = false
				data = rc.ID
			}
		}
	case "undo":
		if s.rc.ID == "" {
			e = errors.New("本次没有可撤回的安装")
		} else {
			e = undo(s.game, s.rc)
			if e == nil {
				s.rc = receipt{}
				data = true
			}
		}
	case "speed":
		var t string
		t, e = str()
		if e == nil {
			if s.m.Demo || s.key == "" {
				e = errors.New("请先连接账户并载入真实模组")
			} else {
				data, e = s.n.speedContext(r.Context(), t, s.key, s.m, s.who)
			}
		}
	case "quit":
		s.key = ""
		s.who = profile{}
		data = true
		if s.shutdown != nil {
			go func() { time.Sleep(180 * time.Millisecond); s.shutdown() }()
		}
	default:
		http.NotFound(w, r)
		return
	}
	if e != nil {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]any{"error": e.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"data": data})
}
func launch(link string) error {
	if runtime.GOOS != "windows" {
		return exec.Command("xdg-open", link).Start()
	}
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		base := os.Getenv(v)
		if base != "" {
			p := filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`)
			if _, e := os.Stat(p); e == nil {
				return exec.Command(p, "--app="+link, "--no-first-run").Start()
			}
		}
	}
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", link).Start()
}
func main() {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	s := &state{token: nonce(), host: ln.Addr().String(), n: newAPI(), m: demoMod(), last: time.Now()}
	s.Prefs, _ = prefsDir()
	srv := &http.Server{Handler: http.HandlerFunc(s.handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 90 * time.Second, IdleTimeout: 30 * time.Second}
	s.shutdown = func() { srv.Close() }
	link := "http://" + s.host + "/#" + s.token
	if len(os.Args) > 1 && os.Args[1] == "--preview" {
		fmt.Println(link)
	} else if e = launch(link); e != nil {
		fmt.Println("Open in a browser:", link)
	}
	go func() {
		for range time.Tick(time.Minute) {
			s.Lock()
			idle := time.Since(s.last) > 5*time.Minute
			s.Unlock()
			if idle {
				srv.Close()
				return
			}
		}
	}()
	srv.Serve(ln)
}
