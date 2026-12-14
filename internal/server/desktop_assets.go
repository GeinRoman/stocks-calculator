package server

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// AssetMiddleware connects a desktop webview's same-origin /api routes to the
// loopback server. Static files are served by the desktop host's asset handler.
func (s *DesktopServer) AssetMiddleware(next http.Handler) http.Handler {
	target, _ := url.Parse(s.URL()) // URL is constructed from a bound TCP listener.
	proxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api")
		r.URL.RawPath = ""
		originalDirector(r)
		r.Host = target.Host
		// The loopback server validates the capability and peer. The webview's
		// virtual origin cannot equal the loopback origin, so do not forward it.
		r.Header.Del("Origin")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent untrusted frames from acquiring access to the native bridge.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			origins := r.Header.Values("Origin")
			if len(origins) > 1 || (len(origins) == 1 && origins[0] != "null" && origins[0] != "wails://wails" && origins[0] != "http://wails.localhost" && origins[0] != s.URL()) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			proxy.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
