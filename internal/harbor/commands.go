package harbor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Command struct {
	File string   `json:"file"`
	Args []string `json:"args"`
}

type Runtime struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	Arch      string `json:"arch,omitempty"`
	Available bool   `json:"available"`
}

// Deliberately omit app secrets, cloud credentials, NODE_OPTIONS, Python
// startup hooks, and proxy credentials from children.
func environment(vars []Variable) []string {
	pairs := []string{}
	skip := make(map[string]bool)
	for _, v := range vars {
		if v.Value != "" {
			pairs = append(pairs, v.Name+"="+v.Value)
			skip[strings.ToUpper(v.Name)] = true
		}
	}
	for _, key := range []string{"PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "TMP", "TEMP", "TMPDIR", "SystemRoot", "WINDIR", "USERPROFILE", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)", "ComSpec", "PATHEXT", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_RUNTIME_DIR", "DOCKER_HOST", "DOCKER_CONTEXT", "SSL_CERT_FILE", "SSL_CERT_DIR"} {
		if s, ok := os.LookupEnv(key); ok && !skip[strings.ToUpper(key)] {
			pairs = append(pairs, key+"="+s)
		}
	}
	return pairs
}

func locate(cmd string) (string, error) {
	if !filepath.IsAbs(cmd) && strings.ContainsAny(cmd, `/\`) {
		return "", fail("command")
	}
	file, err := exec.LookPath(cmd)
	if err != nil || !filepath.IsAbs(file) || strings.Contains(strings.ToLower(file), `\microsoft\windowsapps\python`) {
		return "", fail("dependency")
	}
	return file, nil
}
func resolve(file string, args ...string) (Command, error) {
	path, e := locate(file)
	if e != nil {
		return Command{}, e
	}
	// Never pass user arguments to cmd.exe. npm and npx on Windows ship as
	// cmd wrappers, so invoke their JavaScript entry points with Node.
	ext := strings.ToLower(filepath.Ext(path))
	if runtime.GOOS == "windows" && (ext == ".cmd" || ext == ".bat" || ext == ".ps1") {
		name := strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
		if name != "npm" && name != "npx" {
			return Command{}, fail("wrapper")
		}
		node, err := locate("node")
		if err != nil {
			return Command{}, err
		}
		for _, root := range []string{filepath.Dir(path), filepath.Dir(node)} {
			cli := filepath.Join(root, "node_modules", "npm", "bin", name+"-cli.js")
			if _, e := os.Stat(cli); e == nil {
				return Command{node, append([]string{cli}, args...)}, nil
			}
		}
		return Command{}, fail("wrapper")
	}
	return Command{path, append([]string{}, args...)}, nil
}
func (c Command) process(ctx context.Context, vars []Variable) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.File, c.Args...)
	cmd.Env = environment(vars)
	cmd.WaitDelay = time.Second
	configureChild(cmd)
	return cmd
}

func runOwned(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	release := trackTree(cmd)
	defer release()
	return cmd.Wait()
}
func probe(ctx context.Context, name string) Runtime {
	result := Runtime{Name: name}
	args := []string{"--version"}
	if name == "node" {
		// npm evaluates cpu against the actual Node build. It may be an
		// x64 process on an ARM machine. Never infer this from GOARCH.
		args = []string{"--print", "process.version + ' ' + process.arch"}
	}
	cmd, e := resolve(name, args...)
	if e != nil {
		return result
	}
	result.Path = cmd.File
	timeout := 5 * time.Second
	// npm and npx load a JavaScript runtime, which can take longer on a cold desktop.
	if name == "npm" || name == "npx" {
		timeout = 15 * time.Second
	}
	child, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	b, e := cmd.process(child, nil).Output()
	if e != nil || len(b) > 512 {
		return result
	}
	ver := strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0])
	if name == "node" {
		version, arch, ok := strings.Cut(ver, " ")
		if !ok || !keyRE.MatchString(arch) || !strings.HasPrefix(version, "v") {
			return result
		}
		ver, result.Arch = version, arch
	}
	if !clean(ver, 155) || ver == "" {
		return result
	}
	result.Available = true
	result.Version = ver
	return result
}
func Runtimes(ctx context.Context) []Runtime {
	names := []string{"node", "npm", "npx", "python", "python3", "uv", "uvx", "docker"}
	out := make([]Runtime, len(names))
	done := make(chan int, len(names))
	for i, n := range names {
		go func() { out[i] = probe(ctx, n); done <- i }()
	}
	for range names {
		<-done
	}
	return out
}
func commandFor(s Server, dir string) (Command, error) {
	if s.Builtin != "" {
		exe, e := os.Executable()
		if e != nil {
			return Command{}, fail("command")
		}
		return Command{exe, []string{"--builtin", s.Builtin}}, nil
	}
	if s.Package != nil {
		return s.Package.launch(dir, s)
	}
	return resolve(s.Command, s.Args...)
}

// Keep files created by a server away from the catalog. This is not a sandbox.
func workDir(dir, id string) (string, error) {
	if !idRE.MatchString(id) {
		return "", fail("invalid")
	}
	for _, part := range []string{"work", id} {
		dir = filepath.Join(dir, part)
		if e := os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
			return "", fail("storage")
		}
		info, e := os.Lstat(dir)
		if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fail("unsafePath")
		}
	}
	return dir, nil
}
