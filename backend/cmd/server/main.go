// Command server runs the Wallhue commerce API.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"wallhue/backend/internal/api"
	"wallhue/backend/internal/catalog"
	"wallhue/backend/internal/texture"
	"wallhue/backend/internal/web"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	webDir := flag.String("web-dir", "../mobile/build/web", "compiled Flutter web directory; empty disables web hosting")
	textureDir := flag.String("texture-dir", "data/textures", "local texture asset and metadata directory")
	flag.Parse()

	store := catalog.NewMemoryStore()
	svc := catalog.NewService(store)
	textures, err := texture.NewService(*textureDir)
	if err != nil {
		log.Fatalf("texture service: %v", err)
	}
	handler := api.NewServerWithTextures(svc, textures)
	if *webDir != "" {
		index := filepath.Join(*webDir, "index.html")
		if _, err := os.Stat(index); err != nil {
			log.Printf("Flutter web UI unavailable at %s; run flutter build web in mobile/ first", *webDir)
		} else {
			handler = web.NewHandler(handler, *webDir)
			log.Printf("serving Flutter web UI from %s", *webDir)
		}
	}
	handler = web.LocalOnly(handler)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	go func() {
		log.Printf("wallhue backend listening on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Print("stopped")
}
