package handler

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strconv"
)

// DesktopCapabilityHeader carries the per-launch capability on desktop API requests.
const DesktopCapabilityHeader = "X-Desktop-Capability"

// NewDesktopHandler constructs desktop-only routes. The capability must be generated
// securely by the desktop host and delivered to its trusted frontend without exposing
// it through an HTTP endpoint. The listener must bind to the same loopback authority.
func NewDesktopHandler(application App, userID int, authority, capability string) (http.Handler, error) {
	host, port, err := net.SplitHostPort(authority)
	portNumber, portErr := strconv.Atoi(port)
	secret, secretErr := hex.DecodeString(capability)
	if application == nil || userID <= 0 || err != nil || host != "127.0.0.1" || portErr != nil || portNumber < 1 || portNumber > 65535 || secretErr != nil || len(secret) != 32 {
		return nil, errors.New("invalid desktop handler configuration")
	}
	h := &handler{app: application}
	identify := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), userIdContextKey, userID)
			next(w, r.WithContext(ctx))
		}
	}
	routes := newRoutes(h, identify, false)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(remoteHost)
		origins := r.Header.Values("Origin")
		capabilities := r.Header.Values(DesktopCapabilityHeader)
		if err != nil || ip == nil || !ip.IsLoopback() || r.Host != authority ||
			len(origins) > 1 || (len(origins) == 1 && origins[0] != "http://"+authority) ||
			len(capabilities) != 1 || subtle.ConstantTimeCompare([]byte(capabilities[0]), []byte(capability)) != 1 {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		routes.ServeHTTP(w, r)
	}), nil
}
