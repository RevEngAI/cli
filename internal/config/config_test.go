package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissing(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "reai.json"))
	if !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("want ErrNotLoggedIn, got %v", err)
	}
}

func TestLoadGhidraPluginWrittenFileNormalisesHosts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reai.json")
	plugin := `{
  "pluginSettings": {
    "apiKey": "key",
    "hostname": "api.example.com/",
    "portalHostname": "https://portal.example.com"
  }
}`
	if err := os.WriteFile(path, []byte(plugin), 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Settings{APIKey: "key", Hostname: "https://api.example.com", PortalHostname: "https://portal.example.com"}
	if *settings != want {
		t.Fatalf("got %+v, want %+v", *settings, want)
	}
}

func TestSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "reai.json")
	in := &Settings{APIKey: "key", Hostname: DefaultHost, PortalHostname: DefaultPortal}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm %v, want 0600", fi.Mode().Perm())
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if *out != *in {
		t.Fatalf("got %+v, want %+v", *out, *in)
	}
}

func TestLoadEmptyKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reai.json")
	if err := os.WriteFile(path, []byte(`{"pluginSettings":{"apiKey":""}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("want ErrNotLoggedIn, got %v", err)
	}
}
