// Command nwm is the Nginx Whitelist Manager backend.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"nginx-whitelist-manager/internal/api"
	"nginx-whitelist-manager/internal/config"
	"nginx-whitelist-manager/internal/database"
	"nginx-whitelist-manager/internal/nginx"
	"nginx-whitelist-manager/internal/services"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	if err := run(); err != nil {
		log.Fatalf("fatal: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if os.Geteuid() == 0 {
		return errors.New("refusing to run as root: use the dedicated service user (see deployment/systemd)")
	}
	if err := os.MkdirAll(cfg.WhitelistDir, 0o755); err != nil {
		log.Printf("warning: cannot create %s (create it and give this user write access): %v", cfg.WhitelistDir, err)
	}
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()

	svc := services.New(cfg, db, nginx.New(cfg))
	created, err := svc.Auth.EnsureAdmin(cfg.AdminUsername, cfg.AdminPassword)
	if err != nil {
		return err
	}
	if created {
		log.Printf("created initial admin user %q", cfg.AdminUsername)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			svc.Auth.PurgeExpired()
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           api.New(cfg, svc).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      3 * time.Minute, // apply can take a while (nginx -t + reload)
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	log.Printf("listening on %s (whitelist dir %s)", cfg.ListenAddr, cfg.WhitelistDir)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
