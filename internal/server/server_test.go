package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/server/sqlite"
	"stocks_calculator/pkg/tokenmanager"
)

func TestNewHTTPServerUsesInjectedDependenciesAndRequiresJWT(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, sqlite.Migrate(ctx, db))
	repository := sqlite.New(db)
	id, err := repository.CreateNewUser(ctx, "test", "unused")
	require.NoError(t, err)
	require.NoError(t, repository.InsertProfile(ctx, "injected", id, true))
	tokens := tokenmanager.New([]byte("test-key"), time.Minute)
	server := NewHTTPServer(repository, tokens, nil, 1234)
	require.Equal(t, ":1234", server.Addr)

	request := httptest.NewRequest(http.MethodGet, "/getprofiles", nil)
	response := httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusUnauthorized, response.Code)
	request = httptest.NewRequest(http.MethodGet, "/getprofiles", nil)
	request.Header.Set("Authorization", "Bearer invalid")
	response = httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusUnauthorized, response.Code)

	request = httptest.NewRequest(http.MethodPost, "/createuser", nil)
	response = httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusBadRequest, response.Code)

	token, err := tokens.GenerateJWT(id)
	require.NoError(t, err)
	request = httptest.NewRequest(http.MethodGet, "/getprofiles", nil)
	request.Header.Set("Authorization", "Bearer "+token.AccessToken)
	response = httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Contains(t, response.Body.String(), "injected")
}
