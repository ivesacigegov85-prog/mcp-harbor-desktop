package harbor

import (
	"os"
	"path/filepath"
	"testing"
)

type missingWrite struct{ testStore }

func (missingWrite) Set(string, string, string) error { return nil }

func TestUnconfirmedKeyStorage(t *testing.T) {
	dir := t.TempDir()
	_, err := openVault(dir, missingWrite{testStore{}})
	verifyCode(t, err, "locked")
	if _, e := os.Stat(filepath.Join(dir, "harbor.db")); !os.IsNotExist(e) {
		t.Fatal("catalog created with unconfirmed key")
	}
}
func TestPackageAliasAndBoundary(t *testing.T) {
	base := t.TempDir()
	physical := filepath.Join(base, "含 空格", "slot")
	dest := filepath.Join(physical, "node_modules", "harbor")
	writeTest(t, filepath.Join(dest, "package.json"), []byte(`{"bin":"index.js"}`))
	writeTest(t, filepath.Join(dest, "index.js"), []byte("void 0"))
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(physical, alias); err != nil {
		t.Log("No directory link privilege, using the OS temp folder as supplied")
		alias = physical
	}
	exe, err := npmEntry(alias, "harbor", "")
	check(t, err)
	if exe != filepath.Join(alias, "node_modules", "harbor", "index.js") {
		t.Fatal("could not resolve package through a directory alias")
	}
	writeTest(t, filepath.Join(dest, "package.json"), []byte(`{"bin":"."}`))
	_, err = npmEntry(alias, "harbor", "")
	verifyCode(t, err, "entry")
	writeTest(t, filepath.Join(base, "outside.js"), []byte("void 0"))
	if os.Symlink(filepath.Join(base, "outside.js"), filepath.Join(dest, "bad.js")) == nil {
		writeTest(t, filepath.Join(dest, "package.json"), []byte(`{"bin":"bad.js"}`))
		_, err = npmEntry(alias, "harbor", "")
		verifyCode(t, err, "entry")
	}
}
