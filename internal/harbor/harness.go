//go:build harness

package harbor

import (
	"crypto/rand"
	"encoding/base64"
	"path/filepath"
)

type volatileKeys struct{}

func (volatileKeys) Set(string, string, string) error { return fail("storage") }

func (volatileKeys) Get(string, string) (string, error) {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawStdEncoding.EncodeToString(b), nil
}
func Isolated(dir string) (*Hub, error) {
	return newHub(filepath.Join(dir, "private"), volatileKeys{}, Adapters(filepath.Join(dir, "home"), filepath.Join(dir, "config"), func(string) string { return "" }))
}
