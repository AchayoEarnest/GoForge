// Command api serves the REST API. It never executes user code.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"goforge/internal/app"
	"goforge/internal/httpapi"
	"goforge/internal/mail"
)

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a, err := app.Open(ctx)
	if err != nil {
		return err
	}
	if err := a.Migrate(ctx); err != nil {
		return err
	}
	if err := a.Seed(ctx); err != nil {
		return err
	}
	if app.Env("SEED_DEMO", "") == "true" {
		if err := demo(ctx, a); err != nil {
			return err
		}
	}
	srv := &http.Server{Addr: app.Env("API_ADDR", "127.0.0.1:8080"), ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second,
		Handler: httpapi.New(a, httpapi.Config{Origin: app.Env("APP_ORIGIN", "http://localhost:3000"),
			SecureCookies: app.Env("SECURE_COOKIES", "true") != "false", ShowDevLinks: app.Env("DEV_SHOW_VERIFY_LINK", "") == "true",
			Mail: mail.Sender{Addr: os.Getenv("SMTP_ADDR"), From: os.Getenv("SMTP_FROM"), User: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASSWORD")}})}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	slog.Info("api listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// demo creates local development accounts. Never enable SEED_DEMO in production.
func demo(ctx context.Context, a *app.App) error {
	pass := os.Getenv("DEMO_PASSWORD")
	if len(pass) < 10 {
		slog.Warn("SEED_DEMO needs DEMO_PASSWORD of 10+ characters; skipping")
		return nil
	}
	for _, u := range [][3]string{{"student@goforge.local", "Demo Student", "student"}, {"admin@goforge.local", "Demo Admin", "admin"}} {
		hash, err := httpapi.HashPassword(pass)
		if err != nil {
			return err
		}
		if _, err := a.DB.ExecContext(ctx, `INSERT INTO users (email,name,password_hash,role,verified_at) VALUES ($1,$2,$3,$4,now())
			ON CONFLICT (email) DO NOTHING`, u[0], u[1], hash, u[2]); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("api", "err", err)
		os.Exit(1)
	}
}
