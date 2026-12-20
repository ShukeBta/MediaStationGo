package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"

	"github.com/ShukeBta/MediaStationGo/internal/config"
)

func applyCPUThreadLimit(cfg *config.Config, logger *zap.Logger) {
	if cfg == nil || cfg.App.MaxCPUThreads < 1 {
		return
	}
	prev := runtime.GOMAXPROCS(cfg.App.MaxCPUThreads)
	if logger != nil {
		logger.Info("runtime CPU thread limit applied",
			zap.Int("max_cpu_threads", cfg.App.MaxCPUThreads),
			zap.Int("previous", prev))
	}
}

func waitForDatabaseUntilSignal(db interface{ DB() (*sql.DB, error) }, logger *zap.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		if _, ok := <-stop; ok {
			cancel()
		}
	}()
	err := waitForDatabase(ctx, db, logger)
	signal.Stop(stop)
	close(stop)
	// Consume a signal already queued at the end of the ping before proceeding
	// to migrations. Signals after Stop use their normal process behavior.
	<-watchDone
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func waitForDatabase(ctx context.Context, db interface{ DB() (*sql.DB, error) }, logger *zap.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return retryDatabasePing(ctx, sqlDB.PingContext, 30, 500*time.Millisecond, func(attempt int, err error) {
		if logger != nil {
			logger.Warn("database not ready; retrying", zap.Int("attempt", attempt), zap.Error(err))
		}
	})
}

func retryDatabasePing(ctx context.Context, ping func(context.Context) error, attempts int, delay time.Duration, onRetry func(int, error)) error {
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := ping(pingCtx)
		cancel()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err == nil || attempt >= attempts || permanentDatabasePingError(err) {
			return err
		}
		if onRetry != nil {
			onRetry(attempt, err)
		}
		timer := time.NewTimer(time.Duration(attempt) * delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// Retrying does not fix a rejected login or an invalid database name. Keep
// those errors actionable immediately while the server retries availability.
func permanentDatabasePingError(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	switch pgErr.Code {
	case "28P01", "28000", "3D000":
		return true
	default:
		return false
	}
}
