// @author Seok Kyun. Choi.
// @since 2026-07-19
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/services/dooray-poll-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/dooray-poll-mcp/internal/targets"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/server"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "설정 파일 경로")
	flag.Parse()

	logger := log.New(os.Stderr, "[dooray-poll-mcp] ", log.LstdFlags)

	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	n := notify.New()
	mgr := scheduler.NewManager(ctx, st, n, logger)
	defer mgr.StopAll()

	apply := func(c config.Config) error {
		built, err := targets.Build(c.Targets)
		if err != nil {
			return err
		}
		mgr.Reconcile(built)
		return nil
	}
	if err := apply(cfg); err != nil {
		return err
	}

	reloadInterval, err := cfg.ReloadIntervalDuration()
	if err != nil {
		return err
	}
	go watchConfig(ctx, *configPath, reloadInterval, logger, apply)

	mcpServer := server.New("dooray-poll-mcp", "0.1.0", st, n)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return mcpServer }, nil)
	httpServer := &http.Server{Addr: cfg.Listen, Handler: handler}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	logger.Printf("타겟 %d개로 폴링 시작, 리슨 주소 %s", len(cfg.Targets), cfg.Listen)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// watchConfig polls path's mtime every interval and calls apply with the
// freshly parsed+validated config whenever it changes, so config.yaml edits
// (adding, removing, or changing a target) take effect without a restart. A
// bad edit is logged and ignored — apply is only called with a config that
// already passed Validate, so a mistake never tears down currently running
// targets.
func watchConfig(ctx context.Context, path string, interval time.Duration, logger *log.Logger, apply func(config.Config) error) {
	var lastMod time.Time
	if fi, err := os.Stat(path); err == nil {
		lastMod = fi.ModTime()
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fi, err := os.Stat(path)
			if err != nil {
				logger.Printf("설정 파일 확인 실패: %v", err)
				continue
			}
			if !fi.ModTime().After(lastMod) {
				continue
			}

			cfg, err := config.Load(path)
			if err != nil {
				logger.Printf("설정 재적용 실패 (이전 설정 유지): %v", err)
				continue
			}
			if err := cfg.Validate(); err != nil {
				logger.Printf("설정 재적용 실패 (이전 설정 유지): %v", err)
				continue
			}
			if err := apply(cfg); err != nil {
				logger.Printf("설정 재적용 실패 (이전 설정 유지): %v", err)
				continue
			}

			lastMod = fi.ModTime()
			logger.Printf("설정 변경 감지 — 타겟 재적용 완료 (%d개)", len(cfg.Targets))
		}
	}
}
