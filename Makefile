PKGS    := pkg/climcp pkg/eventmcp
SVCS    := services/gitlab-mcp services/dooray-mcp services/git-mcp services/github-mcp services/grafana-mcp services/kafka-mcp services/ga4-mcp services/youtube-mcp services/cloudflare-mcp services/aws-mcp services/quality-mcp services/mariadb-mcp services/diskman-mcp services/sysman-mcp services/sshman-mcp services/docker-mcp services/terraform-mcp services/sqlite-mcp services/client-mcp services/sonarqube-mcp services/slack-mcp services/m365-mcp services/google-mcp services/apple-mcp services/telegram-mcp services/gitlab-webhook-mcp services/dooray-webhook-mcp services/github-poll-mcp services/gitlab-poll-mcp services/dooray-poll-mcp services/slack-poll-mcp services/brave-mcp services/notion-mcp services/weather-mcp
MODULES := $(PKGS) $(SVCS)

build:
	@for m in $(MODULES); do echo "▶ build $$m" && (cd $$m && go build ./...) || exit 1; done

test:
	@for m in $(MODULES); do echo "▶ test $$m" && (cd $$m && go test ./...) || exit 1; done

tidy:
	go work sync
	@for m in $(MODULES); do echo "▶ tidy $$m" && (cd $$m && go mod tidy); done

lint:
	@for m in $(MODULES); do echo "▶ lint $$m" && (cd $$m && golangci-lint run ./...) || exit 1; done

install:
	@for m in $(SVCS); do echo "▶ install $$m" && (cd $$m && ./build.sh) || exit 1; done

run:
	goreman start
