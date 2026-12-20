package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ShukeBta/MediaStationGo/internal/config"
)

func TestOpenForStartupDefersPostgresPing(t *testing.T) {
	// An empty temp directory has no PostgreSQL Unix socket, independent of
	// whether a development or CI database is already listening on TCP.
	cfg := &config.Config{}
	cfg.Database.Type = "auto"
	cfg.Database.DSN = fmt.Sprintf("host=%s port=5432 user=postgres dbname=postgres sslmode=disable", t.TempDir())
	if _, err := Open(cfg, nil); err == nil {
		t.Fatal("Open must still check PostgreSQL connectivity")
	}
	db, err := OpenForStartup(cfg, nil)
	if err != nil {
		t.Fatalf("startup pool creation attempted a connection: %v", err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := pool.PingContext(ctx); err == nil {
		t.Fatal("expected the explicit readiness probe to fail")
	}
}
