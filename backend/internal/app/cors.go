package app

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// SetFrontendOrigin configures the browser origin before serving requests.
// In-process callers that omit this method retain the same-host policy.
func (s *Server) SetFrontendOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("FRONTEND_ORIGIN must be an http(s) origin without path, credentials, query, or fragment")
	}
	if u.Scheme == "http" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1" {
		return fmt.Errorf("FRONTEND_ORIGIN requires HTTPS, except for loopback development")
	}
	s.frontendOrigin = u.Scheme + "://" + u.Host
	return nil
}

func (s *Server) handleOrigin(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Add("Vary", "Origin")
	origin := r.Header.Get("Origin")
	if origin == "" && r.Method != http.MethodOptions {
		return true
	}
	allowed := origin != "" && origin == s.frontendOrigin
	if s.frontendOrigin == "" && origin != "" {
		u, err := url.Parse(origin)
		allowed = err == nil && u.Host == r.Host && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" &&
			(u.Scheme == "http" || u.Scheme == "https")
	}
	if !allowed {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Asal permintaan tidak sesuai."})
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	if r.Method != http.MethodOptions {
		return true
	}
	w.Header().Add("Vary", "Access-Control-Request-Method")
	w.Header().Add("Vary", "Access-Control-Request-Headers")
	method := r.Header.Get("Access-Control-Request-Method")
	if method != http.MethodGet && method != http.MethodPost {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Metode permintaan tidak diizinkan."})
		return false
	}
	for _, header := range strings.Split(r.Header.Get("Access-Control-Request-Headers"), ",") {
		if name := strings.TrimSpace(header); name != "" && !strings.EqualFold(name, "Content-Type") {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Header permintaan tidak diizinkan."})
			return false
		}
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusNoContent)
	return false
}
