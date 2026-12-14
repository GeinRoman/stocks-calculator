package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDesktopRequestProtectionAndIdentity(t *testing.T) {
	const authority = "127.0.0.1:41234"
	capability := strings.Repeat("a1", 32)
	for _, tc := range []struct {
		name   string
		change func(*http.Request)
		status int
	}{
		{"same origin", func(r *http.Request) { r.Header.Set("Origin", "http://"+authority) }, http.StatusOK},
		{"no origin", func(*http.Request) {}, http.StatusOK},
		{"missing capability", func(r *http.Request) { r.Header.Del(DesktopCapabilityHeader) }, http.StatusForbidden},
		{"incorrect capability", func(r *http.Request) { r.Header.Set(DesktopCapabilityHeader, strings.Repeat("a2", 32)) }, http.StatusForbidden},
		{"duplicate capability", func(r *http.Request) { r.Header.Add(DesktopCapabilityHeader, capability) }, http.StatusForbidden},
		{"cross origin", func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden},
		{"null origin", func(r *http.Request) { r.Header.Set("Origin", "null") }, http.StatusForbidden},
		{"duplicate origin", func(r *http.Request) {
			r.Header.Add("Origin", "http://"+authority)
			r.Header.Add("Origin", "http://"+authority)
		}, http.StatusForbidden},
		{"dns rebinding", func(r *http.Request) { r.Host = "evil.example:41234" }, http.StatusForbidden},
		{"wrong port", func(r *http.Request) { r.Host = "127.0.0.1:41235" }, http.StatusForbidden},
		{"remote client", func(r *http.Request) { r.RemoteAddr = "192.0.2.1:1234" }, http.StatusForbidden},
		{"malformed peer", func(r *http.Request) { r.RemoteAddr = "invalid" }, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			application := &renameProfileTestApp{}
			h, err := NewDesktopHandler(application, 42, authority, capability)
			require.NoError(t, err)
			r := httptest.NewRequest(http.MethodPatch, "http://"+authority+"/renameprofile", strings.NewReader(`{"name":"old","new_name":"new"}`))
			r.RemoteAddr = "127.0.0.1:33333"
			r.Header.Set(DesktopCapabilityHeader, capability)
			r.Header.Set("X-Forwarded-For", "192.0.2.1")
			tc.change(r)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			if tc.status == http.StatusOK {
				require.True(t, application.called)
				require.Equal(t, 42, application.user)
			} else {
				require.False(t, application.called)
			}
		})
	}
}

func TestDesktopHandlerRejectsInvalidConfigurationAndOmitsAccountRoutes(t *testing.T) {
	capability := strings.Repeat("a1", 32)
	application := &renameProfileTestApp{}
	for _, tc := range []struct {
		user         int
		host, secret string
	}{
		{0, "127.0.0.1:1234", capability},
		{1, "0.0.0.0:1234", capability},
		{1, "localhost:1234", capability},
		{1, "127.0.0.1:0", capability},
		{1, "127.0.0.1:1234", "short"},
	} {
		_, err := NewDesktopHandler(application, tc.user, tc.host, tc.secret)
		require.Error(t, err)
	}
	h, err := NewDesktopHandler(application, 1, "127.0.0.1:1234", capability)
	require.NoError(t, err)
	for _, path := range []string{"/login", "/createuser", "/reftoken", "/docs/"} {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:1234"+path, nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set(DesktopCapabilityHeader, capability)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		require.Equal(t, http.StatusNotFound, w.Code, path)
	}
}
