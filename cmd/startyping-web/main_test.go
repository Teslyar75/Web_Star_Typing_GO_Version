package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOptionsFromFlagsAndEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LISTEN", "127.0.0.1:18090")
	t.Setenv("DATABASE", filepath.Join(dir, "from-env.db"))
	t.Setenv("WEB_DIR", dir)
	t.Setenv("MOBILE_MODULE_DIR", filepath.Join(dir, "mobile"))
	t.Setenv("TTS_CACHE_DIR", filepath.Join(dir, "tts"))
	t.Setenv("DESKTOP_DATA_DIR", filepath.Join(dir, "desktop"))
	t.Setenv("DATA_DIR", dir)

	opts, err := optionsFrom(cliFlags{})
	if err != nil {
		t.Fatal(err)
	}
	if opts.Listen != "127.0.0.1:18090" {
		t.Fatalf("listen %q", opts.Listen)
	}
	if opts.Database != filepath.Join(dir, "from-env.db") {
		t.Fatalf("database %q", opts.Database)
	}
	if opts.DistDir != filepath.Join(dir, "frontend", "dist") {
		t.Fatalf("dist %q", opts.DistDir)
	}

	opts, err = optionsFrom(cliFlags{
		listen:   "127.0.0.1:19090",
		database: filepath.Join(dir, "from-flag.db"),
		webDir:   dir,
		distDir:  filepath.Join(dir, "custom-dist"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if opts.Listen != "127.0.0.1:19090" || opts.Database != filepath.Join(dir, "from-flag.db") {
		t.Fatalf("flags did not override env: %+v", opts)
	}
	if opts.DistDir != filepath.Join(dir, "custom-dist") {
		t.Fatalf("dist flag %q", opts.DistDir)
	}
}

func TestStartupServesCoreRoutes(t *testing.T) {
	dir := t.TempDir()
	module := filepath.Join(dir, "mobile-module")
	if err := os.MkdirAll(module, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "index.html"), []byte("<html>mylingo-module</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(dir, "frontend", "dist")
	if err := os.MkdirAll(dist, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte("<html>star-typing-spa</html>"), 0o600); err != nil {
		t.Fatal(err)
	}

	listen := freeListen(t)
	t.Setenv("LISTEN", listen)
	t.Setenv("DATA_DIR", dir)
	t.Setenv("DATABASE", filepath.Join(dir, "star_typing.db"))
	t.Setenv("WEB_DIR", dir)
	t.Setenv("DIST_DIR", dist)
	t.Setenv("MOBILE_MODULE_DIR", module)
	t.Setenv("TTS_CACHE_DIR", filepath.Join(dir, "tts"))
	t.Setenv("DESKTOP_DATA_DIR", filepath.Join(dir, "desktop"))
	t.Setenv("ORION_OPENCODE_URL", "http://127.0.0.1:4096")
	t.Setenv("WEB_UPDATE_URL", "http://127.0.0.1:8766")
	t.Setenv("TRANSLATE_OFFLINE", "1")
	t.Setenv("NO_LIMITS", "1")
	t.Setenv("SECRET_KEY", "01234567890123456789012345678901xx")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errc := make(chan error, 1)
	go func() {
		errc <- run(ctx, cliFlags{})
	}()

	base := "http://" + listen
	client := &http.Client{Timeout: 5 * time.Second}
	waitOK(t, client, base+"/healthz")

	if _, err := os.Stat(filepath.Join(dir, "star_typing.db")); err != nil {
		t.Fatalf("sqlite: %v", err)
	}

	mustBody(t, client, base+"/healthz", "ok")
	mustOK(t, client, base+"/api/languages")
	mustOK(t, client, base+"/api/tts/voices")
	mustOK(t, client, base+"/api/pilots/roster")
	mustContains(t, client, base+"/", "star-typing-spa")
	mustContains(t, client, base+"/mobile-module/", "mylingo-module")

	guest := postJSON(t, client, base+"/api/pilots/guest", `{}`)
	if guest.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(guest.Body)
		_ = guest.Body.Close()
		t.Fatalf("/api/pilots: %d %s", guest.StatusCode, body)
	}
	_ = guest.Body.Close()

	token := registerPilot(t, client, base)
	mustAuthOK(t, client, base+"/api/docs", token)
	mustAuthOK(t, client, base+"/api/pilots/me", token)

	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestFallbackSPAWhenDistMissing(t *testing.T) {
	dir := t.TempDir()
	listen := freeListen(t)
	t.Setenv("LISTEN", listen)
	t.Setenv("DATA_DIR", dir)
	t.Setenv("DATABASE", filepath.Join(dir, "star_typing.db"))
	t.Setenv("WEB_DIR", dir)
	t.Setenv("DIST_DIR", filepath.Join(dir, "missing-dist"))
	t.Setenv("NO_LIMITS", "1")
	t.Setenv("SECRET_KEY", "01234567890123456789012345678901xx")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errc := make(chan error, 1)
	go func() { errc <- run(ctx, cliFlags{}) }()

	client := &http.Client{Timeout: 5 * time.Second}
	base := "http://" + listen
	waitOK(t, client, base+"/healthz")
	mustContains(t, client, base+"/", "Star Typing")

	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func freeListen(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func waitOK(t *testing.T, client *http.Client, url string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
			last = errStatus(resp.StatusCode)
		} else {
			last = err
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("server not ready at %s: %v", url, last)
}

func errStatus(code int) error {
	return &statusError{code: code}
}

type statusError struct{ code int }

func (e *statusError) Error() string { return http.StatusText(e.code) }

func get(t *testing.T, client *http.Client, url string) *http.Response {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func mustOK(t *testing.T, client *http.Client, url string) {
	t.Helper()
	resp := get(t, client, url)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %s", url, resp.StatusCode, body)
	}
}

func mustBody(t *testing.T, client *http.Client, url, want string) {
	t.Helper()
	resp := get(t, client, url)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
		t.Fatalf("%s: %d %s", url, resp.StatusCode, body)
	}
}

func mustContains(t *testing.T, client *http.Client, url, want string) {
	t.Helper()
	mustBody(t, client, url, want)
}

func mustAuthOK(t *testing.T, client *http.Client, url, token string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %s", url, resp.StatusCode, body)
	}
}

func postJSON(t *testing.T, client *http.Client, url, body string) *http.Response {
	t.Helper()
	resp, err := client.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func registerPilot(t *testing.T, client *http.Client, base string) string {
	t.Helper()
	resp, err := client.Post(base+"/api/pilots/register", "application/json", strings.NewReader(`{"callsign":"WebPilot","pin":"1234"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("register: %d %s", resp.StatusCode, body)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	tok, _ := out["token"].(string)
	if tok == "" {
		t.Fatalf("no token: %s", body)
	}
	return tok
}
