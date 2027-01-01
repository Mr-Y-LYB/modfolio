package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const zipCap = 32 << 20
const unpackCap = 64 << 20

type bundle struct {
	ID, Name, Version string
	Files             map[string][]byte
	Size              int
}
type planView struct {
	ID, Name, Version string
	Files             []string
	Size              int
}

func (b bundle) view() planView {
	v := planView{b.ID, b.Name, b.Version, []string{}, b.Size}
	for k := range b.Files {
		v.Files = append(v.Files, k)
	}
	sort.Strings(v.Files)
	return v
}

var component = regexp.MustCompile(`^[A-Za-z0-9 _()\[\].-]{1,90}$`)
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(?:\.|$)`)
var packID = regexp.MustCompile(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)+$`)

func safeName(n string) bool {
	if len(n) > 210 || strings.Contains(n, "\\") {
		return false
	}
	for _, c := range strings.Split(n, "/") {
		if !component.MatchString(c) || c[0] == '.' || reserved.MatchString(c) || strings.HasSuffix(c, ".") || strings.HasSuffix(c, " ") {
			return false
		}
	}
	return true
}
func inspect(data []byte) (bundle, error) {
	var b = bundle{Files: map[string][]byte{}}
	if len(data) > zipCap {
		return b, errors.New("ZIP 超过 32 MiB，请自主安装")
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil || len(z.File) > 512 {
		return b, errors.New("不是可识别的 ZIP，或条目超过 512 个")
	}
	all := map[string][]byte{}
	fold := map[string]bool{}
	base := ""
	found := false
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if !safeName(n) || len(n) == 0 || f.Mode()&os.ModeSymlink != 0 {
			return b, errors.New("不支持此路径或链接，不会安装")
		}
		k := strings.ToLower(n)
		if fold[k] {
			return b, errors.New("压缩包有重复文件名")
		}
		fold[k] = true
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() || f.UncompressedSize64 > 16<<20 {
			return b, errors.New("不支持特殊文件或大文件")
		}
		switch strings.ToLower(path.Ext(n)) {
		case ".json", ".png", ".txt", ".md":
		default:
			return b, errors.New("此包包含未支持的文件类型；仅支持 Content Patcher 纯数据包，请自主安装")
		}
		if b.Size+int(f.UncompressedSize64) > unpackCap {
			return b, errors.New("解压后超过 64 MiB")
		}
		r, err := f.Open()
		if err != nil {
			return b, err
		}
		v, err := io.ReadAll(io.LimitReader(r, 16<<20+1))
		r.Close()
		if err != nil || len(v) != int(f.UncompressedSize64) {
			return b, errors.New("压缩包损坏")
		}
		b.Size += len(v)
		all[n] = v
		if strings.EqualFold(path.Base(n), "manifest.json") {
			if found {
				return b, errors.New("有多个清单，请自主安装")
			}
			base = strings.TrimSuffix(n, path.Base(n))
			found = true
		}
	}
	if !found {
		return b, errors.New("缺少 SMAPI manifest.json，请自主安装")
	}
	for n, v := range all {
		if !strings.HasPrefix(n, base) {
			return b, errors.New("包内含多个独立目录，请自主安装")
		}
		k := strings.TrimPrefix(n, base)
		b.Files[k] = v
	}
	var man struct {
		Name, Version, UniqueID, EntryDll string
		ContentPackFor                    struct{ UniqueID string }
	}
	if json.Unmarshal(b.Files["manifest.json"], &man) != nil || man.EntryDll != "" || !strings.EqualFold(man.ContentPackFor.UniqueID, "Pathoschild.ContentPatcher") || !packID.MatchString(man.UniqueID) || !safeName(man.UniqueID) || len(man.UniqueID) > 72 || man.Name == "" || man.Version == "" {
		return b, errors.New("仅支持识别到的 Content Patcher 纯内容包，无 DLL")
	}
	var content struct{ Changes []json.RawMessage }
	if json.Unmarshal(b.Files["content.json"], &content) != nil || content.Changes == nil {
		return b, errors.New("缺少有效的 content.json / Changes")
	}
	b.ID = man.UniqueID
	b.Name = man.Name
	b.Version = man.Version
	return b, nil
}

// Never merge into existing directories. Stage and undo outside Mods; original user files remain untouched.
type receipt struct {
	ID, Name, Version, Stamp string
	Hashes                   map[string]string
}

func hash(x []byte) string { h := sha256.Sum256(x); return hex.EncodeToString(h[:]) }
func gameRoot(dir string) (*os.Root, error) {
	if dir == "" || !filepath.IsAbs(dir) {
		return nil, errors.New("请选择游戏根目录")
	}
	real, e := filepath.EvalSymlinks(dir)
	if e != nil || !strings.EqualFold(filepath.Clean(real), filepath.Clean(dir)) {
		return nil, errors.New("请选真实游戏目录，不接受链接")
	}
	r, e := os.OpenRoot(dir)
	if e != nil {
		return nil, e
	}
	ok := func(p string, d bool) bool {
		s, e := r.Lstat(p)
		return e == nil && s.Mode()&os.ModeSymlink == 0 && s.IsDir() == d && (d || s.Mode().IsRegular())
	}
	if !ok("Mods", true) || !ok("Stardew Valley.exe", false) || !ok("StardewModdingAPI.exe", false) {
		r.Close()
		return nil, errors.New("目录须含 Stardew Valley.exe、StardewModdingAPI.exe 与 Mods；本工具不会代装这些前置")
	}
	return r, nil
}
func localFolder(r *os.Root, n string) error {
	e := r.Mkdir(n, 0700)
	if e != nil && !errors.Is(e, fs.ErrExist) {
		return e
	}
	v, e := r.Lstat(n)
	if e != nil || !v.IsDir() || v.Mode()&os.ModeSymlink != 0 {
		return errors.New("不接受链接或同名文件")
	}
	return nil
}
func install(dir string, b bundle) (receipt, error) {
	r, e := gameRoot(dir)
	if e != nil {
		return receipt{}, e
	}
	defer r.Close()
	rc := receipt{b.ID, b.Name, b.Version, nonce(), map[string]string{}}
	dst := filepath.Join("Mods", b.ID)
	if _, e = r.Lstat(dst); !errors.Is(e, fs.ErrNotExist) {
		return rc, errors.New("目标目录已存在：为保护原文件不覆盖，请自主处理冲突")
	}
	for _, n := range []string{".modfolio", ".modfolio/receipts"} {
		if e = localFolder(r, n); e != nil {
			return rc, e
		}
	}
	stage := ".modfolio/stage-" + rc.Stamp
	if e = r.Mkdir(stage, 0700); e != nil {
		return rc, e
	}
	defer r.RemoveAll(stage)
	for n, v := range b.Files {
		p := filepath.Join(stage, filepath.FromSlash(n))
		if e = r.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return rc, e
		}
		f, e := r.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return rc, e
		}
		_, e = f.Write(v)
		cl := f.Close()
		if e != nil || cl != nil {
			return rc, errors.New("写入未完成")
		}
		rc.Hashes[n] = hash(v)
	}
	rp := ".modfolio/receipts/" + rc.Stamp + ".json"
	f, e := r.OpenFile(rp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return rc, e
	}
	e = json.NewEncoder(f).Encode(rc)
	cl := f.Close()
	if e != nil || cl != nil {
		r.Remove(rp)
		return rc, errors.New("安装收据写入失败")
	}
	if _, e = r.Lstat(dst); !errors.Is(e, fs.ErrNotExist) {
		r.Remove(rp)
		return rc, errors.New("目标发生变化，已停止")
	}
	if e = r.Rename(stage, dst); e != nil {
		r.Remove(rp)
		return rc, e
	}
	return rc, nil
}
func undo(dir string, rc receipt) error {
	r, e := gameRoot(dir)
	if e != nil {
		return e
	}
	defer r.Close()
	dst := filepath.Join("Mods", rc.ID)
	info, e := r.Lstat(dst)
	if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("安装目录不可用")
	}
	sub, e := r.OpenRoot(dst)
	if e != nil {
		return e
	}
	cnt := 0
	e = fs.WalkDir(sub.FS(), ".", func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		h, ok := rc.Hashes[p]
		v, e := d.Info()
		if !ok || e != nil || !v.Mode().IsRegular() || v.Size() > 16<<20 {
			return errors.New("发现新增或改动的文件，不自动撤回")
		}
		x, e := sub.ReadFile(filepath.FromSlash(p))
		if e != nil || hash(x) != h {
			return errors.New("文件已修改，不自动撤回")
		}
		cnt++
		return nil
	})
	sub.Close()
	if e != nil {
		return e
	}
	if cnt != len(rc.Hashes) {
		return errors.New("文件数量已变化，不自动撤回")
	}
	if e = localFolder(r, ".modfolio/withdrawn"); e != nil {
		return e
	}
	to := ".modfolio/withdrawn/" + rc.Stamp
	if _, e = r.Lstat(to); !errors.Is(e, fs.ErrNotExist) {
		return errors.New("备份位置已存在")
	}
	if e = r.Rename(dst, to); e != nil {
		return e
	}
	return nil
}
func demoZip() []byte {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for n, s := range map[string]string{"manifest.json": `{"Name":"月叶温室（演示）","Version":"1.2.0","UniqueID":"Modfolio.Moonleaf","ContentPackFor":{"UniqueID":"Pathoschild.ContentPatcher"}}`, "content.json": `{"Format":"2.0.0","Changes":[]}`, "README.txt": "Modfolio synthetic fixture: no game assets. Demo only."} {
		f, _ := w.Create("Moonleaf/" + n)
		fmt.Fprint(f, s)
	}
	w.Close()
	return out.Bytes()
}
