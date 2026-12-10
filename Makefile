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

# 릴리스 패키지(.deb·.rpm)를 만드는 nfpm — 버전은 scripts/release/package.sh의 NFPM_VERSION 한 줄이 소유한다.
# release.yml과 로컬이 같은 진입점을 쓴다. GOBIN(기본 $(go env GOPATH)/bin)에 설치된다.
NFPM_VERSION := $(shell sed -n 's/^NFPM_VERSION="\(.*\)"/\1/p' scripts/release/package.sh)

.PHONY: nfpm-install
nfpm-install:
	GOWORK=off go install github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION)
