package harbor

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/zalando/go-keyring"
	_ "modernc.org/sqlite"
)

// KeyStore is replaceable in tests only. Never fall back to an on-disk key.
type KeyStore interface {
	Get(string, string) (string, error)
	Set(string, string, string) error
}
type systemKeys struct{}

func (systemKeys) Get(s, k string) (string, error) { return keyring.Get(s, k) }
func (systemKeys) Set(s, k, v string) error        { return keyring.Set(s, k, v) }

type vault struct {
	db   *sql.DB
	aead cipher.AEAD
	path string
}

func DataDir() (string, error) {
	base, e := os.UserConfigDir()
	if e != nil {
		return "", fail("storage")
	}
	return filepath.Join(base, Product), nil
}
func openVault(dir string, ks KeyStore) (*vault, error) {
	if os.MkdirAll(dir, 0700) != nil {
		return nil, fail("storage")
	}
	file := filepath.Join(dir, "harbor.db")
	keyName := "local-" + digest([]byte(filepath.Clean(dir)))[:24]
	secret, err := ks.Get(Product, keyName)
	if errors.Is(err, keyring.ErrNotFound) {
		if _, e := os.Stat(file); !os.IsNotExist(e) {
			return nil, fail("locked")
		}
		raw := make([]byte, 32)
		rand.Read(raw)
		secret = base64.RawStdEncoding.EncodeToString(raw)
		err = ks.Set(Product, keyName, secret)
		// Some key stores may acknowledge writes before an access problem is
		// reported. Do not create a catalog unless the key can be read back.
		if err == nil {
			saved, readErr := ks.Get(Product, keyName)
			if readErr != nil || saved != secret {
				return nil, fail("locked")
			}
		}
	}
	key, de := base64.RawStdEncoding.DecodeString(secret)
	if err != nil || de != nil || len(key) != 32 {
		return nil, fail("locked")
	}
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCMWithRandomNonce(block)
	db, e := sql.Open("sqlite", file)
	if e != nil {
		return nil, fail("storage")
	}
	db.SetMaxOpenConns(1)
	_, e = db.Exec(`PRAGMA busy_timeout=3000;PRAGMA synchronous=FULL;
 CREATE TABLE IF NOT EXISTS records (k TEXT PRIMARY KEY, v BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS events (n INTEGER PRIMARY KEY, v BLOB NOT NULL);`)
	if e != nil {
		db.Close()
		return nil, fail("storage")
	}
	if e = os.Chmod(file, 0600); e != nil {
		db.Close()
		return nil, fail("storage")
	}
	return &vault{db, aead, dir}, nil
}
func (v *vault) seal(k string, data []byte) []byte { return v.aead.Seal(nil, nil, data, []byte(k)) }
func (v *vault) read(k string, out any) error {
	var buf []byte
	e := v.db.QueryRow("SELECT v FROM records WHERE k=?", k).Scan(&buf)
	if errors.Is(e, sql.ErrNoRows) {
		return e
	}
	if e != nil {
		return fail("storage")
	}
	plain, e := v.aead.Open(nil, nil, buf, []byte(k))
	if e != nil || json.Unmarshal(plain, out) != nil {
		return fail("locked")
	}
	return nil
}
func (v *vault) save(k string, data any) error {
	payload := v.seal(k, encode(data))
	_, e := v.db.Exec("INSERT INTO records VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v", k, payload)
	if e != nil {
		return fail("storage")
	}
	return nil
}
func (v *vault) load() (*Database, error) {
	var d Database
	e := v.read("catalog", &d)
	if errors.Is(e, sql.ErrNoRows) {
		d = initial()
		e = v.save("catalog", d)
	}
	if e != nil {
		return nil, e
	}
	if d.active() == nil || d.Verified == nil {
		return nil, fail("locked")
	}
	return &d, nil
}
func (v *vault) log(id, code, level, detail string, ms int64) {
	// Closed vocabulary only. Never persist transport text, stderr, tool data or credentials.
	if !keyRE.MatchString(detail) || credentialRE.MatchString(detail) {
		detail = ""
	}
	entry := Event{now(), id, code, level, detail, ms}
	_, _ = v.db.Exec(`INSERT INTO events(v) VALUES(?); DELETE FROM events WHERE n <= (SELECT MAX(n)-1000 FROM events)`, v.seal("event", encode(entry)))
}
func (v *vault) events(limit int) ([]Event, error) {
	items := []Event{}
	rows, e := v.db.Query("SELECT v FROM events ORDER BY n DESC LIMIT ?", limit)
	if e != nil {
		return nil, fail("storage")
	}
	defer rows.Close()
	for rows.Next() {
		var value []byte
		var ev Event
		if rows.Scan(&value) != nil {
			return nil, fail("storage")
		}
		p, e := v.aead.Open(nil, nil, value, []byte("event"))
		if e != nil || json.Unmarshal(p, &ev) != nil {
			return nil, fail("locked")
		}
		items = append(items, ev)
	}
	return items, rows.Err()
}
func (v *vault) keys(prefix string) ([]string, error) {
	rows, e := v.db.Query("SELECT k FROM records WHERE k LIKE ? ORDER BY rowid DESC", prefix+"%")
	if e != nil {
		return nil, fail("storage")
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if rows.Scan(&k) != nil {
			return nil, fail("storage")
		}
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	return out, rows.Err()
}
