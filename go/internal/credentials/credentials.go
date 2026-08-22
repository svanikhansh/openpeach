// Package credentials manages local-only placeholder credentials stored at
// ~/.openpeach/credentials.json. This is NOT a security boundary — real auth
// against a backend is a separate, not-yet-built piece.
package credentials

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// LocalCredentials mirrors the TS LocalCredentials shape exactly.
type LocalCredentials struct {
	Token     string `json:"token"`
	Tier      string `json:"tier"`
	CreatedAt string `json:"createdAt"`
}

func getOpenPeachDir(homeDir string) string {
	return filepath.Join(homeDir, ".openpeach")
}

// GetCredentialsPath returns the full path to the credentials file.
func GetCredentialsPath(homeDir string) string {
	return filepath.Join(getOpenPeachDir(homeDir), "credentials.json")
}

func homeDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}

// CreateLocalCredentials generates a random token and writes the placeholder
// credentials file with restricted permissions (0o600).
func CreateLocalCredentials() (*LocalCredentials, error) {
	hd := homeDir()
	openPeachDir := getOpenPeachDir(hd)
	if err := os.MkdirAll(openPeachDir, 0o700); err != nil {
		return nil, err
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}

	creds := &LocalCredentials{
		Token:     hex.EncodeToString(buf),
		Tier:      "free",
		CreatedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}

	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')

	credsPath := GetCredentialsPath(hd)
	if err := os.WriteFile(credsPath, data, 0o600); err != nil {
		return nil, err
	}

	return creds, nil
}

// ReadLocalCredentials loads and validates the local credentials file.
// Returns nil if the file doesn't exist or is malformed.
func ReadLocalCredentials() (*LocalCredentials, error) {
	return ReadLocalCredentialsFrom(homeDir())
}

// ReadLocalCredentialsFrom loads credentials from a specific home directory.
func ReadLocalCredentialsFrom(homeDir string) (*LocalCredentials, error) {
	data, err := os.ReadFile(GetCredentialsPath(homeDir))
	if err != nil {
		return nil, err
	}

	var creds LocalCredentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, err
	}

	if !isValid(&creds) {
		return nil, errors.New("invalid credentials format")
	}

	return &creds, nil
}

// ReadLocalTier returns the tier from credentials, defaulting to "free".
func ReadLocalTier() string {
	creds, err := ReadLocalCredentials()
	if err != nil || creds == nil {
		return "free"
	}
	return creds.Tier
}

// RemoveLocalCredentials deletes the credentials file. Returns true if the
// file was deleted, false if it didn't exist.
func RemoveLocalCredentials() (bool, error) {
	err := os.Remove(GetCredentialsPath(homeDir()))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func isValid(creds *LocalCredentials) bool {
	if creds == nil {
		return false
	}
	if creds.Token == "" {
		return false
	}
	if creds.Tier != "free" {
		return false
	}
	if creds.CreatedAt == "" {
		return false
	}
	_, err := time.Parse(time.RFC3339, creds.CreatedAt)
	return err == nil
}