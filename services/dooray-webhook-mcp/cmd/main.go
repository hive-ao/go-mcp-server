// @author Seok Kyun. Choi.
// @since 2026-07-09
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/services/dooray-webhook-mcp/internal/webhook"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/server"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/webhookhttp"
	"gopkg.in/yaml.v3"
)

type config struct {
	Listen      string `yaml:"listen"`
	DBPath      string `yaml:"db_path"`
	WebhookPath string `yaml:"webhook_path"`
	Source      string `yaml:"source"`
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
		cfg.Listen = ":8083"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "dooray-webhook-mcp.db"
	}
	if cfg.Source == "" {
		cfg.Source = "dooray"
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
	if cfg.WebhookPath == "" {
		return fmt.Errorf("webhook_path 설정이 비어 있습니다 — Dooray는 시크릿 헤더를 지원하지 않으므로, " +
			"추측 불가능한 랜덤 경로(예: /webhook/dooray/<임의의 긴 문자열>)를 반드시 설정해야 합니다")
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	n := notify.New()

	mux := http.NewServeMux()
	// Dooray 웹훅 등록에는 시크릿/서명 필드가 없다 — verify를 nil로 두고,
	// 대신 webhook_path 자체의 추측 불가능한 경로 세그먼트가 인증을 대신한다
	// (internal/webhook 패키지 doc 참고).
	mux.HandleFunc(cfg.WebhookPath, webhookhttp.Handler(st, n, nil, webhook.Parse(cfg.Source)))

	mcpServer := server.New("dooray-webhook-mcp", "0.1.0", st, n)
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return mcpServer }, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{Addr: cfg.Listen, Handler: mux}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	log.Printf("[dooray-webhook-mcp] 웹훅 %s, MCP /mcp, 리슨 주소 %s", cfg.WebhookPath, cfg.Listen)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
