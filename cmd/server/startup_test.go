package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestRetryDatabasePing(t *testing.T) {
	notReady := errors.New("database not ready")
	for _, tc := range []struct {
		name      string
		readyAt   int
		wantCalls int
		wantErr   error
	}{
		{"success after transient failure", 2, 2, nil},
		{"exhausted attempts", 0, 3, notReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, retries := 0, 0
			err := retryDatabasePing(context.Background(), func(ctx context.Context) error {
				calls++
				if _, ok := ctx.Deadline(); !ok {
					t.Error("ping must have a deadline")
				}
				if calls == tc.readyAt {
					return nil
				}
				return notReady
			}, 3, 0, func(attempt int, err error) {
				retries++
				if attempt != retries || !errors.Is(err, notReady) {
					t.Errorf("retry callback = (%d, %v)", attempt, err)
				}
			})
			if !errors.Is(err, tc.wantErr) || calls != tc.wantCalls || retries != calls-1 {
				t.Fatalf("result = %v, %d pings, %d retries", err, calls, retries)
			}
		})
	}
}

func TestRetryDatabasePingCancelsBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	retrying := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- retryDatabasePing(ctx, func(context.Context) error { return errors.New("not ready") }, 2, time.Hour, func(int, error) {
			close(retrying)
		})
	}()
	select {
	case <-retrying:
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("ping did not reach retry")
	}
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("retry error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("backoff did not honor cancellation")
	}
}

func TestRetryDatabasePingDistinguishesPostgresErrors(t *testing.T) {
	for _, tc := range []struct {
		code string
		want int
	}{
		{"28P01", 1}, {"28000", 1}, {"3D000", 1}, {"57P03", 3},
	} {
		t.Run(tc.code, func(t *testing.T) {
			calls := 0
			failure := fmt.Errorf("postgres: %w", &pgconn.PgError{Code: tc.code})
			err := retryDatabasePing(context.Background(), func(context.Context) error {
				calls++
				return failure
			}, 3, 0, nil)
			if calls != tc.want || !errors.Is(err, failure) {
				t.Fatalf("pings = %d; error = %v", calls, err)
			}
		})
	}
}
