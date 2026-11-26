package comfygateway

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadComfyCookieJarReadsNetscapeCookies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.txt")
	content := "# Netscape HTTP Cookie File\n" +
		"#HttpOnly_comfy.example\tFALSE\t/\tFALSE\t2147483647\tcomfy_session\tsession-value\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write cookies: %v", err)
	}
	jar, err := LoadComfyCookieJar(path)
	if err != nil {
		t.Fatalf("LoadComfyCookieJar: %v", err)
	}
	cookies := jar.Cookies(mustURL(t, "http://comfy.example:8188/view"))
	if len(cookies) != 1 || cookies[0].Name != "comfy_session" || cookies[0].Value != "session-value" {
		t.Fatalf("cookies = %#v", cookies)
	}
}

func TestServerViewUsesComfyAuthenticatedClient(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("comfy_session")
		if err != nil || cookie.Value != "session-value" {
			t.Fatalf("cookie = %#v err=%v", cookie, err)
		}
		if r.URL.Path != "/view" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("authenticated-image"))
	}))
	defer comfy.Close()

	jar := newTestCookieJar(t, comfy.URL)
	client := &http.Client{Jar: jar}
	registry, err := LoadRegistry([]string{t.TempDir()})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry:     registry,
		Comfy:        NewComfyClient(comfy.URL, client),
		ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	response, err := http.Get(gateway.URL + "/view?filename=result.png&type=output")
	if err != nil {
		t.Fatalf("GET view: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}
	return parsed
}

func newTestCookieJar(t *testing.T, raw string) http.CookieJar {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New: %v", err)
	}
	parsed := mustURL(t, raw)
	jar.SetCookies(parsed, []*http.Cookie{{
		Name:  "comfy_session",
		Value: "session-value",
		Path:  "/",
	}})
	return jar
}
