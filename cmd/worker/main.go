// Command worker executes queued jobs. It alone needs access to Docker.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"goforge/internal/app"
	"goforge/internal/sandbox"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a, err := app.Open(ctx)
	if err != nil {
		slog.Error("startup", "err", err)
		os.Exit(1)
	}
	if sandbox.LocalMode() {
		slog.Warn("LOCAL MODE: programs run on this machine with NO isolation. Never expose this to other people.")
	}
	slots, err := strconv.Atoi(app.Env("WORKER_CONCURRENCY", "2"))
	if err != nil || slots < 1 {
		slots = 2
	}
	host, _ := os.Hostname()
	var wg sync.WaitGroup
	for range slots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				v, err := a.Redis.Do(ctx, "BRPOP", app.Queue, "5")
				if err != nil {
					time.Sleep(time.Second)
					continue
				}
				if item, ok := v.([]any); ok && len(item) == 2 {
					s, _ := item[1].(string)
					if id, err := strconv.ParseInt(s, 10, 64); err == nil {
						// Finish the job in hand even while shutting down.
						if err := a.Process(context.WithoutCancel(ctx), id); err != nil {
							slog.Error("job", "id", id, "err", err)
						}
					}
				}
			}
		}()
	}
	slog.Info("worker ready", "slots", slots)
	for i := 0; ctx.Err() == nil; i++ {
		if _, err := a.Redis.Do(ctx, "SET", "gf:worker:"+host, "ok", "EX", "20"); err != nil && ctx.Err() == nil {
			slog.Warn("heartbeat", "err", err)
		}
		if i%6 == 0 {
			if err := a.Sweep(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("sweep", "err", err)
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
	wg.Wait()
}
