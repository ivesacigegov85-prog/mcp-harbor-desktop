package harbor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

var (
	npmRE     = regexp.MustCompile(`^(?:@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)
	pythonRE  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	imageRE   = regexp.MustCompile(`^(?:[a-z0-9][a-z0-9._-]*/)*[a-z0-9][a-z0-9._-]*$`)
	releaseRE = regexp.MustCompile(`^[0-9]+(?:\.[0-9a-zA-Z]+)*(?:[-+_][a-zA-Z0-9.-]+)?$`)
	tagRE     = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
)

func (p Package) valid() bool {
	if len(p.Name) > 212 || len(p.Version) > 128 || !clean(p.Origin, 320) || p.Slot != "" && !idRE.MatchString(p.Slot) || strings.Contains(p.Name, "..") {
		return false
	}
	if p.Entry != "" && (!pythonRE.MatchString(p.Entry) || len(p.Entry) > 120 || strings.Contains(p.Entry, "..")) {
		return false
	}
	switch p.Kind {
	case "npm":
		return npmRE.MatchString(p.Name) && releaseRE.MatchString(p.Version)
	case "pypi":
		return pythonRE.MatchString(p.Name) && releaseRE.MatchString(p.Version)
	case "oci":
		return imageRE.MatchString(p.Name) && tagRE.MatchString(p.Version) && !strings.EqualFold(p.Version, "latest")
	}
	return false
}
func (p Package) dir(dir, id string) string { return filepath.Join(dir, "packages", id, p.Slot) }
func venvBin(root, name string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(root, "Scripts", name+".exe")
	}
	return filepath.Join(root, "bin", name)
}
func npmEntry(root, name, entry string) (string, error) {
	pkgRoot := filepath.Join(root, "node_modules", filepath.FromSlash(name))
	buf, e := os.ReadFile(filepath.Join(pkgRoot, "package.json"))
	if e != nil || len(buf) > MaxFile {
		return "", fail("reinstall")
	}
	var m struct {
		Bin any `json:"bin"`
	}
	if json.Unmarshal(buf, &m) != nil {
		return "", fail("package")
	}
	var bin string
	switch b := m.Bin.(type) {
	case string:
		bin = b
	case map[string]any:
		if len(b) == 1 && entry == "" {
			for _, v := range b {
				bin, _ = v.(string)
			}
		} else {
			bin, _ = b[nonempty(entry, filepath.Base(name))].(string)
		}
	}
	if !filepath.IsLocal(bin) {
		return "", fail("entry")
	}
	// Apply the confinement check relative to an open directory. /var on
	// macOS and short Windows TEMP aliases resolve to different lexical paths.
	// Comparing one canonical and one noncanonical path rejects valid files.
	base, e := os.OpenRoot(root)
	if e != nil {
		return "", fail("entry")
	}
	defer base.Close()
	scope, e := base.OpenRoot(filepath.Join("node_modules", filepath.FromSlash(name)))
	if e != nil {
		return "", fail("entry")
	}
	defer scope.Close()
	fi, e := scope.Stat(bin)
	if e != nil || !fi.Mode().IsRegular() {
		return "", fail("entry")
	}
	return filepath.Join(pkgRoot, bin), nil
}

// Each directory must be physically inside the managed catalog. In
// particular, refuse pre-existing links before writing an approved package.
func createPackageDir(dir string, s Server) error {
	if s.Package == nil || !idRE.MatchString(s.ID) || !idRE.MatchString(s.Package.Slot) {
		return fail("invalid")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fail("storage")
	}
	defer root.Close()
	parent := filepath.Join("packages", s.ID)
	for _, part := range []string{"packages", parent} {
		if err := root.Mkdir(part, 0700); err != nil && !os.IsExist(err) {
			return fail("storage")
		}
		fi, err := root.Lstat(part)
		if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return fail("unsafePath")
		}
	}
	if root.Mkdir(filepath.Join(parent, s.Package.Slot), 0700) != nil {
		return fail("storage")
	}
	return nil
}

func (p Package) launch(dir string, s Server) (Command, error) {
	if !p.valid() || !idRE.MatchString(s.ID) {
		return Command{}, fail("package")
	}
	if p.Slot == "" {
		return Command{}, fail("reinstall")
	}
	root := p.dir(dir, s.ID)
	switch p.Kind {
	case "npm":
		script, e := npmEntry(root, p.Name, p.Entry)
		if e != nil {
			return Command{}, e
		}
		return resolve("node", append([]string{script}, s.Args...)...)
	case "pypi":
		return resolve(venvBin(root, nonempty(p.Entry, p.Name)), s.Args...)
	default:
		a := []string{"run", "--rm", "--pull=never", "-i"}
		for _, v := range s.Vars {
			if v.Value != "" {
				a = append(a, "-e", v.Name)
			}
		}
		a = append(a, p.Name+":"+p.Version)
		return resolve("docker", append(a, s.Args...)...)
	}
}
func cleanupPackage(dir, id, slot string) error {
	if !idRE.MatchString(id) || slot != "" && !idRE.MatchString(slot) {
		return fail("invalid")
	}
	root := filepath.Join(dir, "packages")
	if fi, e := os.Lstat(root); os.IsNotExist(e) {
		return nil
	} else if e != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return fail("unsafePath")
	}
	restricted, e := os.OpenRoot(root)
	if e != nil {
		return fail("storage")
	}
	defer restricted.Close()
	if e = restricted.RemoveAll(filepath.Join(id, slot)); e != nil {
		return fail("cleanup")
	}
	return nil
}
func supportsOS(choices []string, osName string) bool {
	if len(choices) == 0 {
		return true
	}
	if slices.Contains(choices, "!"+osName) {
		return false
	}
	return slices.Contains(choices, osName) || slices.Contains(choices, "any") || !slices.ContainsFunc(choices, func(v string) bool { return !strings.HasPrefix(v, "!") })
}
