package app

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFrontendOriginConfiguration(t *testing.T) {
	server := NewServer(nil, true)
	for _, origin := range []string{"", "*", "null", "https://hadir.test/path", "https://hadir.test?x=1", "https://user:pass@hadir.test", "http://hadir.test", "https://hadir.test/#fragment"} {
		if err := server.SetFrontendOrigin(origin); err == nil {
			t.Errorf("accepted invalid origin %q", origin)
		}
	}
	for _, origin := range []string{"https://hadir.test", "https://hadir.test/", "http://localhost:18088", "http://127.0.0.1:18088", "http://[::1]:18088"} {
		if err := server.SetFrontendOrigin(origin); err != nil {
			t.Errorf("rejected valid origin %q: %v", origin, err)
		}
	}
}

func TestCredentialedCORS(t *testing.T) {
	server := NewServer(nil, true)
	frontend := "https://hadir.test"
	if err := server.SetFrontendOrigin(frontend); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, method, origin, requestedMethod, requestedHeaders string
		want                                                    int
	}{
		{"preflight JSON", "OPTIONS", frontend, "POST", "content-type", 204},
		{"preflight XLSX", "OPTIONS", frontend, "POST", "Content-Type", 204},
		{"preflight GET", "OPTIONS", frontend, "GET", "", 204},
		{"auth error readable by FE", "GET", frontend, "", "", 401},
		{"foreign origin", "GET", "https://evil.test", "", "", 403},
		{"lookalike suffix", "GET", frontend + ".evil.test", "", "", 403},
		{"different scheme", "POST", "http://hadir.test", "", "", 403},
		{"different port", "POST", frontend + ":444", "", "", 403},
		{"null origin", "POST", "null", "", "", 403},
		{"foreign preflight", "OPTIONS", "https://evil.test", "POST", "content-type", 403},
		{"preflight without origin", "OPTIONS", "", "POST", "", 403},
		{"disallowed method", "OPTIONS", frontend, "DELETE", "", 403},
		{"disallowed header", "OPTIONS", frontend, "POST", "content-type,x-custom", 403},
		{"CLI without origin", "GET", "", "", "", 401},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, "https://api.hadir.test/api/auth/me", nil)
			if test.origin != "" {
				req.Header.Set("Origin", test.origin)
			}
			req.Header.Set("Access-Control-Request-Method", test.requestedMethod)
			req.Header.Set("Access-Control-Request-Headers", test.requestedHeaders)
			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, req)
			if recorder.Code != test.want {
				t.Fatalf("status %d, want %d", recorder.Code, test.want)
			}
			if recorder.Header().Get("Cache-Control") != "no-store" || !strings.Contains(recorder.Header().Get("Vary"), "Origin") {
				t.Fatal("missing no-store or Vary")
			}
			allowed := recorder.Header().Get("Access-Control-Allow-Origin")
			if test.origin == frontend {
				if allowed != frontend || recorder.Header().Get("Access-Control-Allow-Credentials") != "true" {
					t.Fatal("missing credentialed CORS")
				}
			} else if allowed != "" {
				t.Fatal("CORS origin exposed to untrusted client")
			}
		})
	}
}
