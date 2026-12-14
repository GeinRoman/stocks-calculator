package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/server/desktop"
	"stocks_calculator/internal/server/handler"
)

func TestDesktopAssetsProxyUsesProtectedLoopbackAPI(t *testing.T) {
	ctx := context.Background()
	store, err := desktop.OpenStoreAt(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	require.NoError(t, store.Repository.InsertProfile(ctx, "local", store.UserID, true))
	s, err := NewDesktopServer(store, nil)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- s.Serve() }()
	t.Cleanup(func() { _ = s.Close(); <-done })
	assets := s.AssetMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "asset") }))
	request := func(path, capability string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "http://wails.localhost"+path, nil)
		r.Header.Set("Origin", "http://wails.localhost")
		if capability != "" {
			r.Header.Set(handler.DesktopCapabilityHeader, capability)
		}
		w := httptest.NewRecorder()
		assets.ServeHTTP(w, r)
		return w
	}
	asset := request("/", "")
	require.Equal(t, "asset", asset.Body.String())
	require.Contains(t, asset.Header().Get("Content-Security-Policy"), "frame-src 'none'")
	require.Equal(t, http.StatusForbidden, request("/api/getprofiles", "").Code)
	response := request("/api/getprofiles", s.Capability())
	require.Equal(t, http.StatusOK, response.Code)
	require.True(t, strings.Contains(response.Body.String(), "local"))
	backup := request("/api/getsnapshot", s.Capability())
	require.Equal(t, http.StatusOK, backup.Code)
	bad := httptest.NewRequest(http.MethodGet, "http://wails.localhost/api/getprofiles", nil)
	bad.Header.Set(handler.DesktopCapabilityHeader, s.Capability())
	bad.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	assets.ServeHTTP(w, bad)
	require.Equal(t, http.StatusForbidden, w.Code)
	post := httptest.NewRequest(http.MethodPost, "http://wails.localhost/api/createprofile", strings.NewReader(`{"name":"second","default":false}`))
	post.Header.Set("Origin", "null")
	post.Header.Set(handler.DesktopCapabilityHeader, s.Capability())
	post.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	assets.ServeHTTP(w, post)
	require.Equal(t, http.StatusOK, w.Code)
	restore := httptest.NewRequest(http.MethodPost, "http://wails.localhost/api/installsnapshot", strings.NewReader(backup.Body.String()))
	restore.Header.Set("Origin", "null")
	restore.Header.Set(handler.DesktopCapabilityHeader, s.Capability())
	restore.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	assets.ServeHTTP(w, restore)
	require.Equal(t, http.StatusOK, w.Code)
	profiles, err := store.Repository.GetProfiles(ctx, store.UserID)
	require.NoError(t, err)
	require.Len(t, profiles, 1)
	require.Equal(t, "local", profiles[0].Name)
}
