package httpapi

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"pricefollower.local/web"
)

// Issue #270: security headers on every response.

const wantContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self' https://1.www.s81c.com; img-src 'self' https://img.leboncoin.fr https://m.media-amazon.com https://images-eu.ssl-images-amazon.com; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// assertSecurityHeaders checks the four headers of FR-HTTP-SEC-001 on one response.
func assertSecurityHeaders(t *testing.T, what string, recorder *httptest.ResponseRecorder) {
	t.Helper()
	header := recorder.Header()
	if got := header.Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("%s (status %d): X-Frame-Options %q, want DENY", what, recorder.Code, got)
	}
	if got := header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("%s (status %d): Referrer-Policy %q, want no-referrer", what, recorder.Code, got)
	}
	if got := header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("%s (status %d): X-Content-Type-Options %q, want nosniff", what, recorder.Code, got)
	}
	if got := header.Get("Content-Security-Policy"); got == "" {
		t.Errorf("%s (status %d): no Content-Security-Policy", what, recorder.Code)
	}
}

// builtAssetPaths returns up to one script and one style path of the embedded build, if any.
func builtAssetPaths() []string {
	var paths []string
	entries, err := fs.ReadDir(web.Files, "static/dist/assets")
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		for _, ext := range []string{".js", ".css"} {
			if strings.HasSuffix(name, ext) && !seen[ext] {
				seen[ext] = true
				paths = append(paths, "/assets/"+name)
			}
		}
	}
	return paths
}

// policyDirectives parses a policy into directive name → list of occurrences (each a list of sources).
func policyDirectives(policy string) map[string][][]string {
	directives := map[string][][]string{}
	for _, part := range strings.Split(policy, ";") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		directives[fields[0]] = append(directives[fields[0]], fields[1:])
	}
	return directives
}

func servedPolicy(t *testing.T) string {
	t.Helper()
	server, _ := newSettingsServer(t)
	return request(t, server, http.MethodGet, "/api/v1/items", "", "").Header().Get("Content-Security-Policy")
}

// TC-001
func TestHTTPSecurityHeaders_TC001_EveryOpenModeResponseCarriesTheHeaders(t *testing.T) {
	server, _ := newSettingsServer(t)
	calls := []struct{ method, path, body string }{
		{http.MethodGet, "/", ""},
		{http.MethodGet, "/items/1", ""},
		{http.MethodGet, "/assets/missing.js", ""},
		{http.MethodGet, "/api/v1/items", ""},
		{http.MethodGet, "/api/v1/nope", ""},
		{http.MethodPost, "/api/v1/items", `{}`},
		{http.MethodOptions, "/api/v1/items", ""},
		{http.MethodPatch, "/api/v1/items", ""},
	}
	for _, asset := range builtAssetPaths() {
		calls = append(calls, struct{ method, path, body string }{http.MethodGet, asset, ""})
	}
	for _, call := range calls {
		assertSecurityHeaders(t, call.method+" "+call.path, request(t, server, call.method, call.path, call.body, ""))
	}
}

// TC-002
func TestHTTPSecurityHeaders_TC002_EveryProtectedModeResponseCarriesTheHeaders(t *testing.T) {
	server, database := newSettingsServer(t)
	tokens, _ := renewalUsers(t, server, database, "alice")
	adminPassword, _, err := server.service.ResetAdminPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	admin := login(t, server, "admin", adminPassword)
	for _, call := range []struct{ name, method, path, body, token string }{
		{"items without session", http.MethodGet, "/api/v1/items", "", ""},
		{"login page", http.MethodGet, "/login", "", ""},
		{"wrong credentials", http.MethodPost, "/api/v1/auth/login", `{"username":"alice","password":"wrong password"}`, ""},
		{"invalid JSON", http.MethodPost, "/api/v1/auth/login", `{not json`, ""},
		{"user items", http.MethodGet, "/api/v1/items", "", tokens["alice"]},
		{"user calls the admin API", http.MethodGet, "/api/v1/admin/users", "", tokens["alice"]},
		{"admin API", http.MethodGet, "/api/v1/admin/users", "", admin},
		{"admin items", http.MethodGet, "/api/v1/items", "", admin},
	} {
		assertSecurityHeaders(t, call.name, request(t, server, call.method, call.path, call.body, call.token))
	}
	loggedIn := request(t, server, http.MethodPost, "/api/v1/auth/login", `{"username":"alice","password":"long enough pw"}`, "")
	assertSecurityHeaders(t, "successful login", loggedIn)
}

// TC-003
func TestHTTPSecurityHeaders_TC003_RenewalFrameResponsesCarryTheHeaders(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	gate := make(chan struct{})
	api.driver.setGate(gate)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	assertSecurityHeaders(t, "frame before the first frame", request(t, api.server, http.MethodGet, renewalsPath+"/"+started.ID+"/frame?n=1", "", ""))
	close(gate)
	api.waitRunning(t, "", started.ID)
	assertSecurityHeaders(t, "frame image", request(t, api.server, http.MethodGet, renewalsPath+"/"+started.ID+"/frame?n=1", "", ""))
	assertSecurityHeaders(t, "unknown renewal", request(t, api.server, http.MethodGet, renewalsPath+"/"+strings.Repeat("a", 32)+"/frame", "", ""))
}

func TestHTTPSecurityHeaders_TC003_UnauthenticatedFrameCarriesTheHeaders(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	renewalUsers(t, api.server, api.database, "alice")
	assertSecurityHeaders(t, "frame without session", request(t, api.server, http.MethodGet, renewalsPath+"/"+strings.Repeat("a", 32)+"/frame", "", ""))
}

// TC-004
func TestHTTPSecurityHeaders_TC004_PolicyIsIdenticalEverywhere(t *testing.T) {
	open, _ := newSettingsServer(t)
	protected, database := newSettingsServer(t)
	renewalUsers(t, protected, database, "alice")
	var policies []string
	for _, server := range []*Server{open, protected} {
		for _, call := range []struct{ method, path string }{
			{http.MethodGet, "/"},
			{http.MethodGet, "/items/7"},
			{http.MethodGet, "/api/v1/items"},
			{http.MethodGet, "/api/v1/nope"},
			{http.MethodDelete, "/api/v1/items"},
			{http.MethodPost, "/api/v1/auth/login"},
		} {
			policies = append(policies, request(t, server, call.method, call.path, "", "").Header().Get("Content-Security-Policy"))
		}
	}
	for i, policy := range policies {
		if policy != wantContentSecurityPolicy {
			t.Fatalf("response %d: policy\n %q\nwant\n %q", i, policy, wantContentSecurityPolicy)
		}
	}
}

// TC-005
func TestHTTPSecurityHeaders_TC005_RequiredDirectivesAppearOnceWithExactSources(t *testing.T) {
	directives := policyDirectives(servedPolicy(t))
	for name, want := range map[string]string{"default-src": "'self'", "frame-ancestors": "'none'", "base-uri": "'self'", "form-action": "'self'"} {
		got := directives[name]
		if len(got) != 1 || strings.Join(got[0], " ") != want {
			t.Errorf("%s: occurrences %v, want once with %s", name, got, want)
		}
	}
}

// TC-006
func TestHTTPSecurityHeaders_TC006_ImageSourcesAreExactlyTheAcceptedHosts(t *testing.T) {
	got := policyDirectives(servedPolicy(t))["img-src"]
	want := "'self' https://img.leboncoin.fr https://m.media-amazon.com https://images-eu.ssl-images-amazon.com"
	if len(got) != 1 || strings.Join(got[0], " ") != want {
		t.Fatalf("img-src occurrences %v, want once with %s", got, want)
	}
}

// TC-007
func TestHTTPSecurityHeaders_TC007_NoWildcardAndScriptsOnlyFromSelf(t *testing.T) {
	directives := policyDirectives(servedPolicy(t))
	if len(directives) == 0 {
		t.Fatal("no policy")
	}
	for name, occurrences := range directives {
		for _, sources := range occurrences {
			for _, source := range sources {
				if strings.Contains(source, "*") {
					t.Errorf("%s has wildcard source %q", name, source)
				}
			}
		}
	}
	scripts := directives["script-src"]
	if scripts == nil {
		scripts = directives["default-src"]
	}
	if len(scripts) != 1 || strings.Join(scripts[0], " ") != "'self'" {
		t.Errorf("script sources %v, want exactly 'self'", scripts)
	}
}

// TC-009
func TestHTTPSecurityHeaders_TC009_APISpecificationDocumentsThePolicy(t *testing.T) {
	content, err := os.ReadFile("../../API_SPECIFICATION.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	start := strings.Index(text, "- Security headers")
	if start < 0 {
		t.Fatal("API_SPECIFICATION.md has no \"Security headers\" convention")
	}
	section := text[start:]
	if end := strings.Index(section, "\n## "); end >= 0 {
		section = section[:end]
	}
	for _, want := range []string{"Content-Security-Policy", "X-Frame-Options: DENY", "Referrer-Policy: no-referrer", "X-Content-Type-Options",
		"default-src 'self'", "frame-ancestors 'none'", "base-uri 'self'", "form-action 'self'",
		"https://img.leboncoin.fr", "https://m.media-amazon.com", "https://images-eu.ssl-images-amazon.com", wantContentSecurityPolicy} {
		if !strings.Contains(section, want) {
			t.Errorf("security headers convention does not name %q", want)
		}
	}
}
