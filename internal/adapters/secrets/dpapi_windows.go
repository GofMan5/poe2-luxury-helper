//go:build windows

// Package secrets encrypts user credentials (such as POESESSID) with Windows DPAPI
// so they are never written to disk or logs in plaintext.
package secrets

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// DPAPIStore persists an encrypted JSON map using current-user Windows DPAPI.
type DPAPIStore struct {
	mu   sync.Mutex
	path string
}

// NewStore opens or creates a DPAPI-protected credential store in the user config dir.
func NewStore(appDir string) (*DPAPIStore, error) {
	if err := os.MkdirAll(appDir, 0o700); err != nil {
		return nil, fmt.Errorf("create secrets dir: %w", err)
	}
	return &DPAPIStore{path: filepath.Join(appDir, "secrets.dpapi")}, nil
}

// Get decrypts and retrieves a secret value by key (returns empty string if absent).
func (s *DPAPIStore) Get(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadAll()
	if err != nil {
		return "", err
	}
	return m[key], nil
}

// Set encrypts and stores a secret value under key.
func (s *DPAPIStore) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadAll()
	if err != nil {
		return err
	}
	m[key] = value
	return s.saveAll(m)
}

// Delete removes a secret entry.
func (s *DPAPIStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadAll()
	if err != nil {
		return err
	}
	delete(m, key)
	return s.saveAll(m)
}

func (s *DPAPIStore) loadAll() (map[string]string, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read secrets file: %w", err)
	}
	if len(raw) == 0 {
		return map[string]string{}, nil
	}
	enc, err := base64.StdEncoding.DecodeString(string(raw))
	if err != nil {
		return nil, fmt.Errorf("decode secrets blob: %w", err)
	}
	dec, err := dpapiDecrypt(enc)
	if err != nil {
		return nil, fmt.Errorf("dpapi decrypt: %w", err)
	}
	defer clear(dec)
	var m map[string]string
	if err := json.Unmarshal(dec, &m); err != nil {
		return nil, fmt.Errorf("unmarshal secrets: %w", err)
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

func (s *DPAPIStore) saveAll(m map[string]string) error {
	plain, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal secrets: %w", err)
	}
	defer clear(plain)
	enc, err := dpapiEncrypt(plain)
	if err != nil {
		return fmt.Errorf("dpapi encrypt: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(enc)
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(encoded), 0o600); err != nil {
		return fmt.Errorf("write secrets tmp: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace secrets file: %w", err)
	}
	return nil
}

func dpapiEncrypt(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	defer func() { _, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data))) }() //nolint:gosec // DPAPI allocated buffer cleanup
	res := make([]byte, out.Size)
	copy(res, unsafe.Slice(out.Data, out.Size)) //nolint:gosec // copy DPAPI output before LocalFree
	return res, nil
}

func dpapiDecrypt(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	defer func() { _, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data))) }() //nolint:gosec // DPAPI allocated buffer cleanup
	res := make([]byte, out.Size)
	copy(res, unsafe.Slice(out.Data, out.Size)) //nolint:gosec // copy DPAPI output before LocalFree
	return res, nil
}
