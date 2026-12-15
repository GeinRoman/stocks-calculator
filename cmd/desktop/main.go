//go:build desktop

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	frontend "stocks_calculator/frontend"
	"stocks_calculator/internal/server"
	"stocks_calculator/internal/server/desktop"
	"stocks_calculator/internal/server/moex"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (result error) {
	store, err := desktop.OpenStore(context.Background())
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, store.Close()) }()
	market, err := moex.New(100)
	if err != nil {
		return fmt.Errorf("initialize MOEX client: %w", err)
	}
	service, err := server.NewDesktopServer(store, market)
	if err != nil {
		return err
	}
	done := make(chan struct{})
	var serveErr error
	go func() { serveErr = service.Serve(); close(done) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := service.Shutdown(ctx); err != nil {
			result = errors.Join(result, err, service.Close())
		}
		<-done
		if serveErr != nil {
			result = errors.Join(result, fmt.Errorf("desktop backend: %w", serveErr))
		}
	}()
	assets, err := frontend.Assets()
	if err != nil {
		return fmt.Errorf("load desktop assets: %w", err)
	}
	bridge := &DesktopBridge{service: service}
	return wails.Run(&options.App{
		Title: "Stock Portfolio Rebalancer", Width: 1200, Height: 800, MinWidth: 360, MinHeight: 480,
		AssetServer: &assetserver.Options{Assets: assets, Middleware: service.AssetMiddleware},
		Bind:        []interface{}{bridge},
		OnStartup: func(ctx context.Context) {
			bridge.setContext(ctx)
			go func() {
				<-done
				if serveErr != nil {
					log.Printf("Desktop backend stopped: %v", serveErr)
					wailsruntime.Quit(ctx)
				}
			}()
		},
	})
}
