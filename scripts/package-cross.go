//go:build ignore

// Cross-host packager for the experimental purego builds.
// Use pnpm cross to produce and inspect the archive payloads.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"debug/elf"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type item struct {
	path string
	body []byte
	mode int64
}

var epoch = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func require(ok bool) {
	if !ok {
		panic("archive verification failed")
	}
}
func read(path string) []byte { b, e := os.ReadFile(path); must(e); return b }
func pack(items []item) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tarfile := tar.NewWriter(gz)
	for _, f := range items {
		must(tarfile.WriteHeader(&tar.Header{Name: "./" + f.path, Size: int64(len(f.body)), Mode: f.mode, ModTime: epoch, Typeflag: tar.TypeReg}))
		_, e := tarfile.Write(f.body)
		must(e)
	}
	must(tarfile.Close())
	must(gz.Close())
	return buf.Bytes()
}
func checkTar(raw []byte, items []item) {
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	must(e)
	t := tar.NewReader(gz)
	for _, f := range items {
		head, e := t.Next()
		must(e)
		require(head.Name == "./"+f.path && head.Mode == f.mode)
		b, e := io.ReadAll(t)
		must(e)
		require(bytes.Equal(b, f.body))
	}
	_, e = t.Next()
	require(e == io.EOF)
	_, e = io.Copy(io.Discard, gz)
	must(e)
	must(gz.Close())
}
func deb(filename string, control []byte, items []item) {
	fields := []item{{"debian-binary", []byte("2.0\n"), 0644}, {"control.tar.gz", pack([]item{{"control", control, 0644}}), 0644}, {"data.tar.gz", pack(items), 0644}}
	var buf bytes.Buffer
	buf.WriteString("!<arch>\n")
	for _, f := range fields {
		fmt.Fprintf(&buf, "%-16s%-12d%-6d%-6d%-8o%-10d%c\n", f.path+"/", epoch.Unix(), 0, 0, 0100644, len(f.body), 96)
		buf.Write(f.body)
		if len(f.body)%2 != 0 {
			buf.WriteByte('\n')
		}
	}
	must(os.WriteFile(filename, buf.Bytes(), 0644))
	data := read(filename)
	require(string(data[:8]) == "!<arch>\n")
	off := 8
	for i, f := range fields {
		require(strings.TrimSpace(string(data[off:off+16])) == f.path+"/")
		length, e := strconv.Atoi(strings.TrimSpace(string(data[off+48 : off+58])))
		must(e)
		off += 60
		b := data[off : off+length]
		require(bytes.Equal(b, f.body))
		if i == 1 {
			checkTar(b, []item{{"control", control, 0644}})
		}
		if i == 2 {
			checkTar(b, items)
		}
		off += length + length%2
	}
	require(off == len(data))
}
func macZip(filename string, items []item) {
	const prefix = "MCP Harbor Desktop.app/Contents/"
	out, e := os.Create(filename)
	must(e)
	z := zip.NewWriter(out)
	for _, f := range items {
		h := &zip.FileHeader{Name: prefix + f.path, Method: zip.Deflate, Modified: epoch}
		h.SetMode(os.FileMode(f.mode))
		w, e := z.CreateHeader(h)
		must(e)
		_, e = w.Write(f.body)
		must(e)
	}
	must(z.Close())
	must(out.Close())
	r, e := zip.OpenReader(filename)
	must(e)
	defer r.Close()
	require(len(r.File) == len(items))
	for i, f := range r.File {
		require(f.Name == prefix+items[i].path && f.Mode().Perm() == os.FileMode(items[i].mode))
		rc, e := f.Open()
		must(e)
		b, e := io.ReadAll(rc)
		must(e)
		must(rc.Close())
		require(bytes.Equal(b, items[i].body))
	}
}
func main() {
	version, target := os.Args[1], os.Args[2]
	platform, arch, ok := strings.Cut(target, "-")
	require(ok && (arch == "amd64" || arch == "arm64"))
	label := map[string]string{"amd64": "x64", "arm64": "arm64"}[arch]
	binaryPath := "build/cross/" + target
	exe := read(binaryPath)
	notices := read(binaryPath + ".txt")
	license := read("LICENSE")
	file := "release/MCP-Harbor-Desktop-" + version + "-"
	switch platform {
	case "linux":
		obj, e := elf.Open(binaryPath)
		must(e)
		require(obj.Class == elf.ELFCLASS64 && obj.Machine == map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[arch])
		must(obj.Close())
		file += "linux-" + label + "-experimental.deb"
		control := strings.NewReplacer("@VERSION@", version, "@ARCH@", arch).Replace(string(read("packaging/linux/control")))
		deb(file, []byte(strings.TrimSpace(control)+"\n"), []item{
			{"usr/bin/mcp-harbor", exe, 0755},
			{"usr/share/applications/mcp-harbor.desktop", read("packaging/linux/mcp-harbor.desktop"), 0644},
			{"usr/share/icons/hicolor/256x256/apps/mcp-harbor.png", read("assets/harbor.png"), 0644},
			{"usr/share/doc/mcp-harbor/copyright", license, 0644},
			{"usr/share/doc/mcp-harbor/THIRD-PARTY-NOTICES.txt", notices, 0644},
		})
	case "darwin":
		obj, e := macho.Open(binaryPath)
		must(e)
		require(obj.Type == macho.TypeExec && obj.Cpu == map[string]macho.Cpu{"amd64": macho.CpuAmd64, "arm64": macho.CpuArm64}[arch])
		must(obj.Close())
		file += "macos-" + label + "-experimental.zip"
		icon := read("build/cross/Harbor.icns")
		require(string(icon[:4]) == "icns" && int(binary.BigEndian.Uint32(icon[4:8])) == len(icon))
		macZip(file, []item{
			{"MacOS/Harbor", exe, 0755},
			{"Info.plist", bytes.ReplaceAll(read("packaging/macos/Info.plist"), []byte("@VERSION@"), []byte(version)), 0644},
			{"Resources/Harbor.icns", icon, 0644},
			{"Resources/LICENSE.txt", license, 0644},
			{"Resources/THIRD-PARTY-NOTICES.txt", notices, 0644},
		})
	default:
		panic("unrecognized platform")
	}
	fmt.Println("Checked architecture, archive entries, executable permissions and bytes:", file)
}
