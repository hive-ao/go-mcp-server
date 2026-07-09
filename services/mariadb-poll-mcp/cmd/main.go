// @author Seok Kyun. Choi.
// @since 2026-07-09
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/syakuis/mariadb-poll-mcp/internal/poll"
	"github.com/syakuis/pkg/eventmcp/notify"
	"github.com/syakuis/pkg/eventmcp/scheduler"
	"github.com/syakuis/pkg/eventmcp/server"
	"github.com/syakuis/pkg/eventmcp/store"
	"gopkg.in/yaml.v3"
)

type config struct {
	Listen          string `yaml:"listen"`
	DBPath          string `yaml:"db_path"`
	DSN             string `yaml:"dsn"`
	Table           string `yaml:"table"`
	TimestampColumn string `yaml:"timestamp_column"`
	PKColumn        string `yaml:"pk_column"`
	PollInterval    string `yaml:"poll_interval"`
	Source          string `yaml:"source"`
	EventType       string `yaml:"event_type"`
}

func (c config) pollInterval() (time.Duration, error) {
	if c.PollInterval == "" {
		return 30 * time.Second, nil
	}
	return time.ParseDuration(c.PollInterval)
}

func loadConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}

	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return config{}, fmt.Errorf("설정 파일을 파싱할 수 없습니다: %w", err)
	}

	if cfg.Listen == "" {
		cfg.Listen = ":8081"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "mariadb-poll-mcp.db"
	}
	if cfg.Source == "" {
		cfg.Source = "mariadb"
	}
	if cfg.EventType == "" {
		cfg.EventType = "row_changed"
	}
	return cfg, nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "설정 파일 경로")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	interval, err := cfg.pollInterval()
	if err != nil {
		return fmt.Errorf("poll_interval을 해석할 수 없습니다: %w", err)
	}

	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return fmt.Errorf("MariaDB 연결 실패: %w", err)
	}
	defer db.Close()

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	logger := log.New(os.Stderr, "[mariadb-poll-mcp] ", log.LstdFlags)
	n := notify.New()
	pollFunc := poll.New(poll.Config{
		DB:              db,
		Table:           cfg.Table,
		TimestampColumn: cfg.TimestampColumn,
		PKColumn:        cfg.PKColumn,
		Source:          cfg.Source,
		EventType:       cfg.EventType,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := scheduler.Run(ctx, interval, cfg.Source, cfg.Table, pollFunc, st, n, logger); err != nil && err != context.Canceled {
			logger.Printf("scheduler 종료: %v", err)
		}
	}()

	mcpServer := server.New("mariadb-poll-mcp", "0.1.0", st, n)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return mcpServer }, nil)
	httpServer := &http.Server{Addr: cfg.Listen, Handler: handler}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	logger.Printf("%s 테이블 폴링 시작 (주기 %s), 리슨 주소 %s", cfg.Table, interval, cfg.Listen)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
