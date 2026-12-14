package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/server/desktop"
	"stocks_calculator/internal/server/handler"
)

func TestDesktopServerLifecycleAndLocalIdentity(t *testing.T) {
	ctx := context.Background()
	store, err := desktop.OpenStoreAt(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	require.NoError(t, store.Repository.InsertProfile(ctx, "local-profile", store.UserID, true))
	otherID, err := store.Repository.CreateNewUser(ctx, "other", "unused")
	require.NoError(t, err)
	require.NoError(t, store.Repository.InsertProfile(ctx, "other-profile", otherID, true))
	s, err := NewDesktopServer(store, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	addr, ok := s.listener.Addr().(*net.TCPAddr)
	require.True(t, ok)
	require.Equal(t, "127.0.0.1", addr.IP.String())
	require.NotZero(t, addr.Port)
	require.Len(t, s.Capability(), 64)
	errCh := make(chan error, 1)
	go func() { errCh <- s.Serve() }()
	client := &http.Client{Timeout: 5 * time.Second}
	request := func(path, secret, origin string) (int, string) {
		req, err := http.NewRequest(http.MethodGet, s.URL()+path, nil)
		require.NoError(t, err)
		if secret != "" {
			req.Header.Set(handler.DesktopCapabilityHeader, secret)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		res, err := client.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		return res.StatusCode, string(body)
	}
	status, _ := request("/getprofiles", "", "")
	require.Equal(t, http.StatusForbidden, status)
	status, _ = request("/getprofiles", s.Capability(), "https://evil.example")
	require.Equal(t, http.StatusForbidden, status)
	status, body := request("/getprofiles", s.Capability(), s.URL())
	require.Equal(t, http.StatusOK, status)
	require.Contains(t, body, "local-profile")
	require.NotContains(t, body, "other-profile")
	spoofed, err := http.NewRequest(http.MethodGet, s.URL()+"/getprofiles", nil)
	require.NoError(t, err)
	spoofed.Header.Set(handler.DesktopCapabilityHeader, s.Capability())
	spoofed.Header.Set("X-User-Id", "2")
	res, err := client.Do(spoofed)
	require.NoError(t, err)
	spoofedBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, string(spoofedBody), "local-profile")
	require.NotContains(t, string(spoofedBody), "other-profile")

	other, err := NewDesktopServer(store, nil)
	require.NoError(t, err)
	require.NotEqual(t, s.Capability(), other.Capability())
	require.NotEqual(t, s.URL(), other.URL())
	require.NoError(t, other.Shutdown(ctx)) // Also closes a listener that never served.
	require.NoError(t, s.Shutdown(ctx))
	select {
	case err := <-errCh:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
}

func TestDesktopServerRequiresStore(t *testing.T) {
	_, err := NewDesktopServer(nil, nil)
	require.Error(t, err)
	_, err = NewDesktopServer(&desktop.Store{}, nil)
	require.Error(t, err)
}

func TestWebServerDoesNotAcceptDesktopCapability(t *testing.T) {
	web := NewHTTPServer(nil, nil, nil, 0)
	req, err := http.NewRequest(http.MethodGet, "http://example.test/getprofiles", nil)
	require.NoError(t, err)
	req.Header.Set(handler.DesktopCapabilityHeader, strings.Repeat("a1", 32))
	w := httptest.NewRecorder()
	web.Handler.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
