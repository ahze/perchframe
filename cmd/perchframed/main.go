package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/ahze/perchframe/internal/api"
	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/mdns"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/web"
)

func main() {
	cfg := config.Load()

	mediaStore, err := media.NewStore(cfg.DataDir)
	if err != nil {
		log.Fatalf("init media store: %v", err)
	}
	uiFS, err := web.DistFS()
	if err != nil {
		log.Fatalf("load embedded ui: %v", err)
	}

	bn := birdnet.NewClient(cfg.BirdNETURL, cfg.Go2RTCURL)
	wc := weather.NewClient()
	wp := wallpanel.NewClient(cfg.WallPanelURL)

	srv := api.NewServer(cfg, bn, mediaStore, wc, wp, uiFS)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	srv.StartBackground(ctx)
	go mdns.NewAdvertiser(cfg.ListenAddr, cfg.Title).Run(ctx)

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(_ net.Listener) context.Context { return ctx },
	}

	go func() {
		log.Printf("perchframed listening on %s (birdnet=%s)", cfg.ListenAddr, cfg.BirdNETURL)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
