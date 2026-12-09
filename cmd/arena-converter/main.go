package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"arena-converter/internal/config"
	"arena-converter/internal/media"
	"arena-converter/internal/server"
	"arena-converter/internal/tray"
)

const defaultAddr = "127.0.0.1:17842"

// appVersion is overridden at release build time via -ldflags "-X main.appVersion=v1.0.0".
var appVersion = "dev"

func main() {
	noBrowserFlag := flag.Bool("no-browser", false, "do not auto-open browser")
	flag.Parse()

	noBrowser := *noBrowserFlag || os.Getenv("ARENA_NO_BROWSER") == "1"
	addr := os.Getenv("ARENA_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	baseURL := "http://" + addr

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if isAlreadyRunning(baseURL) {
			if !noBrowser {
				_ = openBrowser(baseURL)
			}
			return
		}
		log.Fatalf("не удалось занять адрес %s: %v", addr, err)
	}

	bins, err := media.Resolve()
	if err != nil {
		_ = ln.Close()
		log.Fatalf("ошибка ffmpeg/ffprobe: %v", err)
	}

	store, err := config.NewStore("")
	if err != nil {
		_ = ln.Close()
		log.Fatalf("ошибка загрузки config.json: %v", err)
	}

	srv := server.New(store, bins)
	srv.SetVersion(appVersion)
	defer srv.Close()

	httpSrv := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	if !noBrowser {
		go func() {
			time.Sleep(150 * time.Millisecond)
			_ = openBrowser(baseURL)
		}()
	}

	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		select {
		case <-sigCh:
			cancelApp()
		case err := <-errCh:
			if err != nil {
				log.Printf("ошибка HTTP-сервера: %v", err)
			}
			cancelApp()
		case <-appCtx.Done():
		}
	}()

	tray.Run(appCtx, tray.Callbacks{
		Tooltip: "Arena Converter (" + appVersion + ")",
		OnOpen: func() {
			_ = openBrowser(baseURL)
		},
		OnCheckUpdate: func() {
			_ = openBrowser(baseURL + "/?checkUpdate=1")
		},
		CanQuit: func() bool {
			return !srv.IsJobRunning()
		},
		OnQuit: func() {
			cancelApp()
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
}

func isAlreadyRunning(baseURL string) bool {
	client := &http.Client{Timeout: 1 * time.Second}
	resp, err := client.Get(baseURL + "/api/health")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
