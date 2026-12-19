package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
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

var version = "dev"

func main() {
	cfg := config.Load()
	cfg.Version = version
	if cfg.ShowVersion {
		fmt.Printf("perchframed %s\n", version)
		os.Exit(0)
	}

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
	if cfg.MDNS {
		go mdns.NewAdvertiserWithVersion(cfg.ListenAddr, cfg.Title, cfg.Version).Run(ctx)
	}

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		TLSConfig:         &tls.Config{NextProtos: []string{"h2", "http/1.1"}},
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(_ net.Listener) context.Context { return ctx },
	}

	rawLn, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		log.Fatalf("listen %s: %v", cfg.ListenAddr, err)
	}
	ln, err := api.WrapDualTLSListener(rawLn, cfg.DataDir)
	if err != nil {
		log.Printf("warning: local HTTPS multiplexer disabled (%v); serving HTTP only", err)
		ln = rawLn
	}

	go func() {
		log.Printf("perchframed %s listening on %s (HTTP + local HTTPS, birdnet=%s)", version, cfg.ListenAddr, cfg.BirdNETURL)
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
