//go:build desktop

package main

import (
	"context"
	"errors"
	"sync"

	"stocks_calculator/internal/server"
	"stocks_calculator/internal/server/desktop"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// DesktopBridge is available only to the trusted Wails application origin.
type DesktopBridge struct {
	service *server.DesktopServer
	mu      sync.RWMutex
	ctx     context.Context
}

func (b *DesktopBridge) setContext(ctx context.Context) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ctx = ctx
}

func (b *DesktopBridge) GetCapability() string { return b.service.Capability() }

func (b *DesktopBridge) SaveBackup(filename, contents string) (string, error) {
	if filename != "snapshot.json" {
		return "", errors.New("invalid backup filename")
	}
	b.mu.RLock()
	ctx := b.ctx
	b.mu.RUnlock()
	if ctx == nil {
		return "", errors.New("desktop window is not ready")
	}
	path, err := wailsruntime.SaveFileDialog(ctx, wailsruntime.SaveDialogOptions{
		Title: "Сохранить резервную копию", DefaultFilename: filename,
		Filters: []wailsruntime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "cancelled", nil
	}
	if err := desktop.SaveBackup(path, contents); err != nil {
		return "", err
	}
	return "saved", nil
}
