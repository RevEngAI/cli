package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/RevEngAI/cli/internal/config"
)

func TestLoginStoresVerifiedKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/iam/me" || r.Header.Get("Authorization") != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, currentUserResponse) // Test response writer cannot fail.
	}))
	defer server.Close()
	configPath := filepath.Join(t.TempDir(), "reai.json")

	stdout, err := run(t, "secret\n", "--config", configPath, "login", "--host", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if stdout != "Logged in to "+server.URL+" as user@example.com.\n" {
		t.Fatalf("stdout %q", stdout)
	}
	settings, err := config.Load(configPath)
	if err != nil {
		t.Fatal(err)
	}
	want := config.Settings{APIKey: "secret", Hostname: server.URL, PortalHostname: config.DefaultPortal}
	if *settings != want {
		t.Fatalf("got %+v, want %+v", *settings, want)
	}
}

func TestLoginRejectedKeyIsNotStored(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(
			w,
			`{"error":{"code":"UNAUTHORIZED","message":"Invalid API key","trace_id":"abc"}}`,
		) // Test response writer cannot fail.
	}))
	defer server.Close()
	configPath := filepath.Join(t.TempDir(), "reai.json")

	_, err := run(t, "bad\n", "--config", configPath, "login", "--host", server.URL)

	if err == nil || !strings.Contains(err.Error(), "Invalid API key (trace ID abc)") {
		t.Fatalf("err %v", err)
	}
	if _, statErr := os.Stat(configPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("config written despite rejected key: %v", statErr)
	}
}

func TestUploadContinuesPastMissingFile(t *testing.T) {
	server := httptest.NewServer(analysisServer(t, func(_ createAnalysisRequest) {}))
	defer server.Close()
	directory := t.TempDir()
	configPath := writeConfig(t, directory, server.URL)
	present := writeFile(t, directory, "present.bin", "x")
	missing := filepath.Join(directory, "missing.bin")

	stdout, err := run(t, "", "--config", configPath, "upload", missing, present)

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err %v", err)
	}
	if stdout != testSha256Hash+"  "+present+"  https://portal.reveng.ai/analyses/42\n" {
		t.Fatalf("stdout %q", stdout)
	}
}

func TestUploadStartsPublicAnalysisWithAutoDetection(t *testing.T) {
	server := httptest.NewServer(analysisServer(t, func(request createAnalysisRequest) {
		want := createAnalysisRequest{Filename: "sample.exe", Sha256Hash: testSha256Hash, AnalysisScope: "PUBLIC"}
		if !reflect.DeepEqual(request, want) {
			t.Errorf("create-analysis request %+v, want %+v", request, want)
		}
	}))
	defer server.Close()
	directory := t.TempDir()
	configPath := writeConfig(t, directory, server.URL)
	sample := writeFile(t, directory, "sample.exe", "test")

	stdout, err := run(t, "", "--config", configPath, "upload", sample)
	if err != nil {
		t.Fatal(err)
	}
	want := testSha256Hash + "  " + sample + "  https://portal.reveng.ai/analyses/42\n"
	if stdout != want {
		t.Fatalf("stdout %q, want %q", stdout, want)
	}
}

func TestUploadPassesAnalysisOptions(t *testing.T) {
	server := httptest.NewServer(analysisServer(t, func(request createAnalysisRequest) {
		want := createAnalysisRequest{
			Filename:      "sample.so",
			Sha256Hash:    testSha256Hash,
			AnalysisScope: "PRIVATE",
			BinaryConfig:  &binaryConfig{Platform: "android", Isa: "arm", FileFormat: "elf"},
		}
		if !reflect.DeepEqual(request, want) {
			t.Errorf("create-analysis request %+v, want %+v", request, want)
		}
	}))
	defer server.Close()
	directory := t.TempDir()
	configPath := writeConfig(t, directory, server.URL)
	sample := writeFile(t, directory, "sample.so", "test")

	_, err := run(
		t,
		"",
		"--config", configPath,
		"upload",
		"--visibility", "private",
		"--platform", "android",
		"--isa", "arm64",
		"--file-format", "elf",
		sample,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUploadRejectsUnknownOption(t *testing.T) {
	directory := t.TempDir()
	configPath := writeConfig(t, directory, "http://unused.invalid")

	_, err := run(t, "", "--config", configPath, "upload", "--isa", "mips", "anything")

	if err == nil || !strings.Contains(err.Error(), "must be one of auto, x86, x86_64, arm64") {
		t.Fatalf("err %v", err)
	}
}

func TestUploadWithUnmetRequirementsSkipsAnalysis(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v3/upload", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
  "analysis_requirements": [{"fields": ["binary_config.packed_password"], "reason": "Archive is password-protected"}],
  "can_extract": false,
  "can_sandbox": false,
  "file_type": "BINARY",
  "filename": "packed.zip",
  "is_archive": true,
  "mime": "application/zip",
  "sha_256_hash": "hash"
}`) // Test response writer cannot fail.
	})
	mux.HandleFunc("POST /v3/analyses", func(w http.ResponseWriter, _ *http.Request) {
		t.Errorf("analysis created despite unmet requirements")
		w.WriteHeader(http.StatusInternalServerError)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	directory := t.TempDir()
	configPath := writeConfig(t, directory, server.URL)
	packed := writeFile(t, directory, "packed.zip", "x")

	stdout, err := run(t, "", "--config", configPath, "upload", packed)

	if err == nil || !strings.Contains(err.Error(), "cannot be analysed as-is: Archive is password-protected") {
		t.Fatalf("err %v", err)
	}
	if stdout != "hash  "+packed+"\n" {
		t.Fatalf("stdout %q", stdout)
	}
}

func TestUploadWithoutCredentials(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "reai.json")

	_, err := run(t, "", "--config", configPath, "upload", "anything")

	if !errors.Is(err, config.ErrNotLoggedIn) {
		t.Fatalf("err %v", err)
	}
}

const testSha256Hash = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

type binaryConfig struct {
	Platform   string `json:"platform"`
	Isa        string `json:"isa"`
	FileFormat string `json:"file_format"`
}

type createAnalysisRequest struct {
	Filename      string        `json:"filename"`
	Sha256Hash    string        `json:"sha_256_hash"`
	AnalysisScope string        `json:"analysis_scope"`
	BinaryConfig  *binaryConfig `json:"binary_config"`
}

func analysisServer(t *testing.T, checkCreateAnalysis func(createAnalysisRequest)) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v3/upload", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, uploadResponse(testSha256Hash)) // Test response writer cannot fail.
	})
	mux.HandleFunc("POST /v3/analyses", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-RevEng-Application") != "reveng-cli/dev" || r.Header.Get("Authorization") != "secret" {
			t.Errorf("create-analysis headers %v", r.Header)
		}
		var request createAnalysisRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decoding create-analysis request: %v", err)
		}
		checkCreateAnalysis(request)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
  "done": false,
  "name": "operations/1",
  "metadata": {"analysis_id": 42, "binary_id": 7, "status": "Queued"}
}`) // Test response writer cannot fail.
	})
	return mux
}

const currentUserResponse = `{
  "created_at": "2026-01-01T00:00:00Z",
  "email": "user@example.com",
  "is_active": true,
  "role": "USER",
  "signs_in_with": "password",
  "user_id": 1,
  "profile": {
    "agent_chat_layout": "default",
    "first_name": "First",
    "last_name": "Last",
    "hide_ai_decompilation_comments": false,
    "hide_example_binaries": false,
    "time_zone": "UTC",
    "username": "user"
  }
}`

func uploadResponse(sha256Hash string) string {
	return `{
  "analysis_requirements": [],
  "can_extract": false,
  "can_sandbox": false,
  "file_type": "BINARY",
  "filename": "file",
  "is_archive": false,
  "mime": "application/octet-stream",
  "sha_256_hash": "` + sha256Hash + `"
}`
}

func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	t.Setenv(apiKeyEnvironmentVariable, "")
	var stdout bytes.Buffer
	command := NewRootCommand()
	command.SetArgs(args)
	command.SetIn(strings.NewReader(stdin))
	command.SetOut(&stdout)
	command.SetErr(io.Discard)
	err := command.ExecuteContext(t.Context())
	return stdout.String(), err
}

func writeConfig(t *testing.T, directory, host string) string {
	t.Helper()
	path := filepath.Join(directory, "reai.json")
	if err := config.Save(
		path,
		&config.Settings{APIKey: "secret", Hostname: host, PortalHostname: config.DefaultPortal},
	); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeFile(t *testing.T, directory, name, content string) string {
	t.Helper()
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
