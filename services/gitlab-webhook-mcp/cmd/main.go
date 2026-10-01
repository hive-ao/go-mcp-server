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
	"github.com/hive-ao/go-mcp-server/services/gitlab-webhook-mcp/internal/webhook"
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
	Secret      string `yaml:"secret"`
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
		cfg.Listen = ":8082"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "gitlab-webhook-mcp.db"
	}
	if cfg.WebhookPath == "" {
		cfg.WebhookPath = "/webhook/gitlab"
	}
	if cfg.Source == "" {
		cfg.Source = "gitlab"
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
	if cfg.Secret == "" {
		return fmt.Errorf("secret 설정이 비어 있습니다 — GitLab 프로젝트 웹훅의 Secret Token과 동일하게 설정하세요")
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	n := notify.New()

	mux := http.NewServeMux()
	mux.HandleFunc(cfg.WebhookPath, webhookhttp.Handler(st, n, webhook.VerifySecret(cfg.Secret), webhook.Parse(cfg.Source)))

	mcpServer := server.New("gitlab-webhook-mcp", "0.1.0", st, n)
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

	log.Printf("[gitlab-webhook-mcp] 웹훅 %s, MCP /mcp, 리슨 주소 %s", cfg.WebhookPath, cfg.Listen)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
