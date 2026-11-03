# MCP 서버 설계

## 목적

기존에 각자 독립적으로 개발된 명령 프로그램(CLI)을 MCP(Model Context Protocol) 서버로 노출해, Claude Code·Codex 같은 MCP 호스트가 `mcp.json` 표준 설정만으로 이 명령들을 도구(tool)로 호출할 수 있게 한다.

1차 대상:

- `gitlab-cli` (`/Volumes/Develop/workspace/devtools/go-gitlab-cli`) → `services/gitlab-mcp`
- `dooray-cli` (`/Volumes/Develop/workspace/devtools/go-dooray-cli`) → `services/dooray-mcp`

두 CLI 모두 이 저장소 밖의 별도 프로젝트로 계속 개발된다. CLI에 명령이 추가되면 해당 MCP 서버에도 대응하는 툴을 추가한다(자동 반영 아님, 아래 "왜 자동 미러링을 하지 않는가" 참고).

**구현 완료.** `pkg/climcp`, `services/gitlab-mcp`(81개 툴, 2026-09-10 `pipeline_job_play` 추가), `services/dooray-mcp`(60개 툴, 2026-09-08 드라이브 18개 추가) 모두 이 설계대로 구현했다. 아래 내용은 설계 결정과 그 근거이며, 실제 코드가 최종 근거다.

이후 `git-cli`(`/Volumes/Develop/workspace/devtools/go-git-cli`) → `services/git-mcp`(13개 툴)도 동일 패턴으로 추가했다(2026-07-13). `git-cli`는 gitlab-cli/dooray-cli와 달리 여러 저장소를 한 번에 다루는 pass-through 도구라 envelope 모양이 다르다 — `data`가 단일 객체가 아니라 저장소별 결과 배열이다. 자세한 내용은 아래 "git-mcp: 저장소별 결과 배열" 절 참고.

같은 날 `github-cli`(`/Volumes/Develop/workspace/devtools/go-github-cli`) → `services/github-mcp`(44개 툴)도 동일 패턴으로 추가했다(2026-07-13). `github-cli`는 gitlab-cli/dooray-cli와 동일하게 API 호출 1번 = 결과 1개 구조라 envelope 모양(단일 객체 `data`)도 동일하다 — git-mcp의 저장소별 배열 예외에 해당하지 않는다.

`grafana-cli`(`/Volumes/Develop/workspace/devtools/go-grafana-cli`) → `services/grafana-mcp`(10개 툴)도 동일 패턴으로 추가했다(2026-07-19). envelope 모양은 다른 넷과 동일(단일 객체 `data`)하지만, `grafana-cli`가 감싸는 내부 SDK(`go-integrations-sdk/pkg/grafana`)가 조회 전용이라 노출 툴이 전부 읽기 전용이고 `internal/tools/delete.go`(항상-거부 삭제 스텁)가 없다는 점이 다른 넷과 다르다. 2026-08-23에 Prometheus/Alerting/Annotations/Tempo 조회 18개를 추가해 10개 → 28개가 됐고, 2026-10-18에 `profile_list`를 더해 29개다 — 자세한 내용은 아래 "grafana-mcp" 절 참고.

`kafka-cli`(`/Users/sk.choi/develop/devtools/go-kafka-cli`) → `services/kafka-mcp`(10개 툴)도 동일 패턴으로 추가했다(2026-08-23). `kafka-cli`가 감싸는 내부 SDK(`go-integrations-sdk/pkg/kafka`)도 조회 전용이지만, grafana-mcp와 달리 `internal/tools/delete.go`(`topic_delete` 항상-거부 스텁 1개)가 있다 — 자세한 내용은 아래 "kafka-mcp" 절 참고.

`ga4-cli`(`go-ga4-cli`) → `services/ga4-mcp`(7개 툴)도 동일 패턴으로 추가했다(2026-10-09). 내부 SDK(`go-integrations-sdk/pkg/ga4`)가 조회 전용이라 노출 툴 전부 읽기 전용이고 항상-거부 스텁이 없다 — 아래 "ga4-mcp" 절 참고.
`cloudflare-cli`(`go-cloudflare-cli`) → `services/cloudflare-mcp`(툴 7개 + 거부 1개)도 같은 패턴이다(2026-10-09) — 아래 "cloudflare-mcp" 절 참고.
`aws-ro-cli`(`go-aws-cli`) → `services/aws-mcp`(툴 9개 + 거부 1개)도 같은 패턴이다(2026-10-09) — 아래 "aws-mcp" 절 참고.
`sonar-cli`(`go-sonar-cli`) → `services/sonarqube-mcp`(툴 7개, 전부 읽기 전용)도 같은 패턴이다(2026-10-10) — 아래 "sonarqube-mcp" 절 참고.
`quality-cli`(`go-quality-cli`, SDK `go-integrations-sdk/pkg/coverage`) → `services/quality-mcp`(툴 2개)도 같은 패턴이다(2026-10-09) — 아래 "quality-mcp" 절 참고.
`youtube-cli`(`go-youtube-cli`, SDK `go-integrations-sdk/pkg/youtube`) → `services/youtube-mcp`(툴 17개 + 거부 5개)도 같은 패턴이다(2026-10-09) — 아래 "youtube-mcp" 절 참고.

`slack-cli`(`/Users/sk.choi/develop/devtools/go-slack-cli`) → `services/slack-mcp`(13개 툴)도 동일 패턴으로 추가했다(2026-08-23). 다른 다섯과 달리 이 서비스는 **쓰기(메시지 송신)가 존재 이유다** — `message_send`/`message_reply`/`dm_send`가 노출되며, `internal/tools/delete.go`(`message_delete` 항상-거부 스텁 1개)는 kafka-mcp와 같은 이유로 있다. Socket Mode(이벤트 수신)는 감싸는 SDK에 없어 어느 툴에도 없다 — 자세한 내용은 아래 "slack-mcp" 절 참고.

## 핵심 결정: 빌드된 CLI 바이너리를 서브프로세스로 실행한다

두 CLI의 재사용 가능한 로직(`internal/api`, `internal/dooray`, `internal/config` 등)은 전부 `internal/` 아래에 있어 Go 언어 규칙상 다른 모듈에서 import할 수 없다. 검토한 대안:

| 방식 | 내용 | 채택 여부 |
|---|---|---|
| A. CLI 리포의 `internal/` → `pkg/` 공개 리팩터링 | 코드 레벨 재사용 | 기각 — 기존 CLI 2개를 건드려야 하고 이번 범위 밖 |
| B. CLI 로직을 이 모노레포에 복사/이식 | 빠름 | 기각 — 원본과 별도로 관리되어 곧 어긋남 |
| **C. 설치된 CLI 바이너리를 서브프로세스로 실행** | `gitlab-cli`/`dooray-cli` 바이너리를 `--agent --json`으로 호출 | **채택** |

두 CLI에는 이미 `--agent` 모드가 구현되어 있다.

- 성공: `{"status":"success","data":...,"meta":{...}}`
- 실패: `{"status":"error","error":{"code":...,"message":...}}`, 결정적 종료 코드(0/1/2=401/3=403/4=404/5=422·400/6=network 등)
- 확인 프롬프트·`$EDITOR` 호출 없이 항상 비대화형으로 동작

이 봉투를 그대로 MCP 툴 응답으로 변환하기만 하면 되므로, MCP 서버는 자격증명이나 API 로직을 전혀 다루지 않는 무상태 어댑터로 남는다. 자격증명은 서브프로세스로 실행되는 CLI가 각자의 기존 설정 파일(`~/.gitlab-cli/config.yaml`, `~/.config/dooray-cli/config.yaml`)을 그대로 읽어 처리한다.

## MCP 코어: 공식 SDK 사용

MCP 프로토콜(초기화, 세션, JSON-RPC 프레이밍, stdio 전송 등)은 직접 구현하지 않고 공식 Go SDK를 사용한다.

- 모듈: `github.com/modelcontextprotocol/go-sdk/mcp` (Anthropic·Google 공동 유지)
- 서버 생성: `mcp.NewServer(&mcp.Implementation{Name: "...", Version: "..."}, nil)`
- 툴 등록: `mcp.AddTool[In, Out any](server, &mcp.Tool{Name, Description}, handler)` — `In`/`Out`은 `json`+`jsonschema` 태그가 붙은 Go 구조체. SDK가 구조체로부터 JSON Schema를 자동 생성한다.
- 실행: `server.Run(ctx, &mcp.StdioTransport{})`

## 구조

```
go-mcp-server/
├── pkg/
│   └── climcp/                          공유 어댑터
│       ├── go.mod
│       ├── runner.go                     서브프로세스 실행 + agent 봉투 파싱
│       ├── binary.go                     바이너리 경로 탐색 (PATH + env override)
│       ├── tempfile.go                   임시 마크다운 파일 기반 실행 (RunWithTempFile)
│       └── tool.go                       RegisterCLITool / RegisterCLIToolWithTempFile / RegisterRefusedTool
│
├── services/
│   ├── gitlab-mcp/
│   │   ├── go.mod
│   │   ├── cmd/main.go                    mcp.NewServer + StdioTransport
│   │   └── internal/tools/                툴 1개 = 파일 1개 + register.go/args.go
│   │       ├── mr.go                      mr_list/view/diff/create/update/close/reopen/approve
│   │       ├── pipeline.go                pipeline_list/view/jobs/job (읽기 전용)
│   │       ├── comment.go                 comment_list/create/update
│   │       ├── discussion.go              discussion_list/create/resolve
│   │       ├── project.go                 project_list/view (읽기 전용)
│   │       ├── group.go                   group_list (읽기 전용)
│   │       ├── file.go                    file_get
│   │       ├── issue.go                   issue_list/view/create/update/close/reopen, issue_comment_list/create/update
│   │       ├── label.go                   label_list/view/create/update
│   │       ├── milestone.go               milestone_list/view/create/update (신규, 2026-07-26)
│   │       ├── search.go                  search_issues/mrs/commits/projects (신규, 2026-07-26)
│   │       ├── timetrack.go               mr_time_*/issue_time_* — registerTimeTrack(entity)로 공유 (신규, 2026-07-26)
│   │       ├── events.go                  mr_events/issue_events — registerEvents(entity)로 공유, read-only (신규, 2026-07-26)
│   │       ├── commit.go                  commit_list/view/compare/comment_list/comment_create/status_list/status_set (신규, 2026-07-26)
│   │       ├── release.go                 release_list/view/create/update (신규, 2026-07-26)
│   │       └── delete.go                  project/group/mr/comment/discussion/label _delete (항상 거부)
│   │
│   └── dooray-mcp/
│       ├── go.mod
│       ├── cmd/main.go
│       └── internal/tools/
│           ├── post.go                    post_list/get/children/create/update/done/workflow
│           ├── post_comment.go            post_comment_list/create
│           ├── wiki.go                    wiki_list/get/create/update
│           ├── wiki_comment.go            wiki_comment_list/create
│           ├── messenger.go               messenger_send/dm/channel_list/channel_members
│           ├── project.go                 project_list/get
│           ├── member.go                  member_me/search/project_list
│           ├── tag.go                     tag_list/get/create/group_update, post_tag_set
│           ├── workflow.go                workflow_list
│           ├── milestone.go               milestone_list/get/create/update
│           └── delete.go                  post/post_comment/wiki/wiki_comment/tag _delete (항상 거부)
│
│   └── git-mcp/
│       ├── go.mod
│       ├── cmd/main.go
│       └── internal/tools/
│           ├── args.go                    baseDirArgs 등 공통 헬퍼
│           ├── repo.go                    repo_status/log/diff/branch_list/remote_list/fetch/pull/checkout
│           ├── clone.go                   repo_clone
│           └── delete.go                  repo_reset_hard/clean_force/push_force/push_delete (항상 거부)
│
│   └── github-mcp/
│       ├── go.mod
│       ├── cmd/main.go
│       └── internal/tools/
│           ├── args.go                    appendStr/Int/Bool/StrSlice 공통 헬퍼
│           ├── repo.go                    repo_list/view/create/update
│           ├── issue.go                   issue_list/view/create/update/close/reopen, issue_comment_*
│           ├── pr.go                      pr_list/view/diff/create/update/close/reopen/merge, pr_comment_*, pr_review_*
│           ├── label.go                   label_list/view/create/update
│           ├── webhook.go                 webhook_apply
│           ├── file.go                    file_get
│           ├── workflow.go                workflow_list
│           ├── run.go                     run_list/view/jobs/job
│           └── delete.go                  repo_delete/label_delete (항상 거부)
│
│   └── grafana-mcp/
│       ├── go.mod
│       ├── cmd/main.go
│       └── internal/tools/
│           ├── args.go                    appendStr/Int 공통 헬퍼
│           ├── dashboard.go               dashboard_list/view
│           ├── folder.go                  folder_list/view
│           ├── datasource.go              datasource_list/view
│           └── loki.go                    loki_query_range/query/labels/label_values
│           (delete.go 없음 — grafana-cli에 삭제 명령 자체가 없음, 조회 전용 SDK)
```

모듈 등록·`require`+`replace`·`go.work` 등록 규칙은 `~/.claude/guidelines/go-monorepo.md`를 그대로 따른다 (반복하지 않음).

### 모듈 경로

- `github.com/syakuis/pkg/climcp`
- `github.com/syakuis/gitlab-mcp`
- `github.com/syakuis/dooray-mcp`
- `github.com/syakuis/git-mcp`
- `github.com/syakuis/github-mcp`
- `github.com/syakuis/grafana-mcp`

## 데이터 흐름

```mermaid
sequenceDiagram
    participant Client as "Claude Code / Codex"
    participant MCP as "gitlab-mcp<br>(MCP Server)"
    participant CLI as "gitlab-cli<br>(subprocess)"
    participant API as "GitLab API"

    Client->>MCP: "MCP tool call: mr_create(...)"
    MCP->>CLI: "exec: gitlab-cli mr create --agent --json ..."
    CLI->>API: "REST 호출"
    API-->>CLI: "응답"
    CLI-->>MCP: "{status, data} JSON 봉투 (stdout)"
    MCP-->>Client: "CallToolResult"
```

```mermaid
graph TD
    A["services/gitlab-mcp"] --> C["pkg/climcp"]
    B["services/dooray-mcp"] --> C
    A -->|"exec"| D["gitlab-cli<br>(PATH에 설치된 바이너리)"]
    B -->|"exec"| E["dooray-cli<br>(PATH에 설치된 바이너리)"]
```

## pkg/climcp 어댑터 개념

```go
// runner.go
type AgentEnvelope struct {
    Status string          `json:"status"`
    Data   json.RawMessage `json:"data,omitempty"`
    Error  *AgentError     `json:"error,omitempty"`
}

type AgentError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

// Run executes bin with args + "--agent" "--json", parses the CLI's agent-mode envelope.
func Run(ctx context.Context, bin string, args []string) (json.RawMessage, error)

// binary.go
// ResolveBinary looks up name on PATH; envVar, if set, overrides the lookup.
func ResolveBinary(name, envVar string) (string, error)

// tempfile.go
// RunWithTempFile writes content to a temp file, runs bin with args plus
// the temp file path, and removes the file afterward.
func RunWithTempFile(ctx context.Context, bin string, args []string, content string) (json.RawMessage, error)

// tool.go
// RegisterCLITool wires an MCP tool to a CLI subcommand invocation.
func RegisterCLITool[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string)

// RegisterCLIToolWithTempFile is RegisterCLITool for commands whose sole
// positional argument is a markdown file (see RunWithTempFile).
func RegisterCLIToolWithTempFile[In any](server *mcp.Server, tool *mcp.Tool, bin string, toArgs func(In) []string, toContent func(In) string)

// RegisterRefusedTool registers an MCP tool that never invokes bin — it
// always returns message as a tool error. Used for delete-shaped operations.
func RegisterRefusedTool[In any](server *mcp.Server, tool *mcp.Tool, message string)
```

`RegisterCLITool`의 핸들러는 내부적으로 `toArgs(input)`으로 CLI 인자를 만들고 `Run`을 호출해, 성공 시 `data`를 MCP 결과 콘텐츠로, 실패 시 `AgentError`를 `IsError: true` MCP 결과로 변환한다. 새 툴을 추가할 때 이 계층은 건드리지 않는다.

### 서비스 쪽 예시 (gitlab-mcp/internal/tools/mr.go 일부)

```go
type MRCreateInput struct {
    Project      string `json:"project" jsonschema:"GitLab project path (group/project)"`
    Title        string `json:"title" jsonschema:"merge request title"`
    SourceBranch string `json:"source_branch" jsonschema:"source branch name"`
    TargetBranch string `json:"target_branch" jsonschema:"target branch name"`
    Description  string `json:"description,omitempty" jsonschema:"merge request description"`
}

func registerMRCreate(s *mcp.Server, bin string) {
    climcp.RegisterCLITool(s, &mcp.Tool{
        Name:        "mr_create",
        Description: "Create a new GitLab merge request",
    }, bin, func(in MRCreateInput) []string {
        args := []string{"mr", "create",
            "--project", in.Project,
            "--title", in.Title,
            "--source-branch", in.SourceBranch,
            "--target-branch", in.TargetBranch,
        }
        if in.Description != "" {
            args = append(args, "--description", in.Description)
        }
        return args
    })
}
```

새 CLI 명령을 MCP 툴로 추가하는 절차: `internal/tools/`에 Input 구조체 + `toArgs` 함수 하나를 작성해 `RegisterCLITool`을 호출하는 파일을 추가한다. 15~20줄 내외.

### 대화형 입력이 있는 CLI 명령 처리

일부 명령(`comment create`, `wiki comment create` 등)은 `--body`를 생략하면 `$EDITOR`를 여는데, `--agent` 모드는 이를 비활성화하고 실패 처리한다. 따라서 MCP 툴의 Input 구조체에서는 CLI 상에서 선택적이던 필드(예: `body`)를 **필수 필드로 승격**한다 — MCP 호출에는 TTY가 없으므로 에디터로 대체할 방법이 없다.

### 마크다운 파일 기반 명령 (Dooray) — 해결됨

`dooray-cli`의 `post create/update`, `wiki create/update`는 로컬 마크다운 파일 경로를 인자로 받는다. 구현 단계에서 `go-dooray-cli/internal/mdparse`를 확인한 결과, frontmatter는 쓰지 않는다 — 첫 `# 제목` 줄을 subject로, **파일 전체 내용**(그 `#` 줄 포함)을 그대로 body로 사용하는 단순한 파서다.

그래서 `climcp.RunWithTempFile(ctx, bin, args, content string)` + `RegisterCLIToolWithTempFile`을 추가해, MCP 입력의 `subject`/`body` 필드로 `# {subject}\n\n{body}\n` 형태의 임시 마크다운 파일을 만들고 그 경로를 CLI에 넘긴 뒤 삭제한다 (`services/dooray-mcp/internal/tools/markdown.go`의 `renderMarkdown`).

### 바이너리 파일 기반 명령 (Dooray 드라이브) — 신규(2026-09-08)

`dooray-cli`의 `drive file upload`/`drive file update`는 로컬 파일 경로를 인자로 받아 그 파일의 베이스네임을 그대로 Dooray 원격 파일명으로 쓰고(`filepath.Base`), `drive file download`는 반대로 `--output <path>`에 파일을 저장할 뿐 내용을 stdout(JSON envelope)으로 돌려주지 않는다. 마크다운 파일 패턴(`RunWithTempFile`)을 그대로 쓸 수 없는 이유는 두 가지다 — (1) 임시 파일명이 고정(`climcp-*.md`)이라 업로드 시 Dooray에 저장될 실제 파일명이 훼손되고, (2) 다운로드는 애초에 "파일을 써서 CLI에 넘기는" 방향이 아니라 "CLI가 쓴 파일을 다시 읽어와야" 하는 반대 방향이라 기존 헬퍼로 표현할 방법이 없다.

- `climcp.RunWithNamedFile(ctx, bin, args, filename string, content []byte)` + `RegisterCLIToolWithNamedFile`: 임시 디렉터리 안에 정확히 `filename`으로 파일을 만들어 그 경로를 CLI에 넘긴다(디렉터리째 정리). MCP 입력은 `content_base64`(base64 인코딩된 바이너리)를 받아 디코드한 뒤 이 헬퍼에 넘긴다 — MCP 툴 응답이 텍스트 콘텐츠라 요청 쪽도 텍스트(base64)로 통일했다.
- `climcp.RunWithOutputFile(ctx, bin, args)` + `RegisterCLIToolWithOutputFile`: 임시 파일 경로를 만들어 `args`에 `--output <path>`를 붙여 실행한 뒤, 그 경로를 다시 읽어 삭제하고 `(CLI의 --agent 메타데이터, 파일 바이트)`를 함께 돌려준다. MCP 응답은 `{"meta": {...}, "content_base64": "..."}` 형태의 JSON 텍스트 하나로 합쳐 반환한다 — MCP `CallToolResult.Content`가 텍스트 콘텐츠 위주라 별도 바이너리 콘텐츠 타입을 새로 배선하지 않고 기존 텍스트 응답 패턴을 그대로 따랐다.
- 두 헬퍼 모두 `pkg/climcp`에 두었다 — Dooray 드라이브 전용이 아니라 "CLI가 파일 경로를 주고받는" 일반적인 상황을 위한 것이라, 다른 서비스(예: 향후 파일을 다루는 CLI)도 재사용할 수 있다.

### 삭제(delete) 명령 처리 — 항상 노출하되 항상 거부

`CLAUDE.md`에 명시된 정책: **삭제 기능은 절대 실제로 수행하지 않는다.** 다만 삭제 툴 자체를 목록에서 빼버리면(자동 미러링 안 함 원칙에 따라 애초에 등록하지 않으면) AI가 "삭제가 가능한지" 자체를 알 수 없어, 왜 안 되는지 애매하게 얼버무리거나 다른 방법으로 우회를 시도할 수 있다. 그래서 삭제류 명령은 **다른 read/write 툴과 동일하게 화이트리스트에 등록**하되, 핸들러가 `climcp.Run`을 호출하는 대신 `climcp.RegisterRefusedTool`로 등록해 CLI/API를 전혀 건드리지 않고 항상 "사람이 직접 해야 한다"는 메시지를 `IsError: true` MCP 결과로 돌려준다. 이 메시지는 MCP 규약상 AI가 반드시 사용자에게 노출해야 하는 실패 결과이므로, 사용자에게 실제로 전달된다.

CLI 자체가 이미 "명령은 있지만 항상 거부"하는 경우(`project delete`, `group delete`, `mr delete`, `post delete`, `tag delete`)든, CLI에서는 실제로 삭제가 되는 경우(`comment delete`, `discussion delete`, `post comment delete`, `wiki delete`, `wiki comment delete`)든 구분 없이 전부 `RegisterRefusedTool`로 등록한다 — CLI가 나중에 실제 삭제를 지원하도록 바뀌어도 MCP 쪽 안전장치는 CLI 동작과 무관하게 유지된다.

## 노출 툴 범위 (화이트리스트)

CLI 명령 전체를 자동으로 미러링하지 않는다. `go-claude-cli`의 `docs/worker.md`에 이미 기록된 원칙 — "GitLab MCP Server는 이슈 생성/조회, MR 생성/조회, 코드리뷰 코멘트 작성 권한만 노출", "Dooray MCP Server도 업무 등록/상태 갱신 범위로 한정" — 을 따른다. CLI 자체가 거부하는 `project delete`/`group delete` 같은 명령뿐 아니라, CLI에서는 허용되지만 LLM이 실수로 호출하면 위험한 명령(`mr delete` 등)도 애초에 등록하지 않는다.

새 CLI 명령이 추가되어도 자동으로 MCP 툴이 되지 않는다 — 개발자가 `internal/tools/`에 파일을 추가해야 노출된다. 이 문서의 목록은 초기 화이트리스트이며, 실제 등록 여부는 `internal/tools/` 코드가 최종 근거다.

### gitlab-mcp

| 툴 | CLI 명령 | 비고 |
|---|---|---|
| `profile_list` | `config profile list` | 읽기. 프로필 이름·호스트·기본 여부(토큰 없음) |
| `mr_list` | `mr list` | 읽기 |
| `mr_view` | `mr view` | 읽기 |
| `mr_diff` | `mr diff` | 읽기 |
| `mr_create` | `mr create` | 쓰기 |
| `mr_update` | `mr update` | 쓰기 |
| `mr_close` | `mr close` | 쓰기 (되돌릴 수 있음 — `mr_reopen`) |
| `mr_reopen` | `mr reopen` | 쓰기 (되돌릴 수 있음) |
| `mr_approve` | `mr approve` | 쓰기 (파괴적이지 않음) |
| `mr_merge` | `mr merge` | 쓰기 (병합 취소 API는 없지만 코드 효과는 revert로 되돌린다. 2026-08-23 재검토로 포함, 아래 문단 참고) |
| `pipeline_list` | `pipeline list` | 읽기 |
| `pipeline_view` | `pipeline view` | 읽기 |
| `pipeline_jobs` | `pipeline job list` | 읽기 (2026-07-22, CLI가 `pipeline jobs`에서 이동) |
| `pipeline_job` | `pipeline job view` | 읽기 (2026-07-22, CLI가 `pipeline job <id>`에서 이동) |
| `pipeline_retry` | `pipeline retry` | 쓰기 (되돌릴 수 있음 — `pipeline_cancel`, 2026-07-22 신설) |
| `pipeline_cancel` | `pipeline cancel` | 쓰기 (되돌릴 수 있음 — `pipeline_retry`, 2026-07-22 신설) |
| `pipeline_job_retry` | `pipeline job retry` | 쓰기 (되돌릴 수 있음 — `pipeline_job_cancel`, 2026-07-22 신설) |
| `pipeline_job_cancel` | `pipeline job cancel` | 쓰기 (되돌릴 수 있음 — `pipeline_job_retry`, 2026-07-22 신설) |
| `pipeline_job_play` | `pipeline job play` | 쓰기 (되돌릴 수 있음 — `pipeline_job_cancel`로 실행 후 취소 가능, 2026-09-10 신설) |
| `pipeline_job_trace` | `pipeline job trace` | 읽기 (job 실패 로그, 2026-07-22 신설) |
| `pipeline_schedule_list`/`view` | `pipeline schedule list`/`view` | 읽기 (2026-10-24 신설) |
| `pipeline_schedule_create`/`update` | `pipeline schedule create`/`update` | 쓰기 (되돌릴 수 있음 — cron·ref·inputs·변수, 2026-10-24 신설) |
| `pipeline_schedule_run` | `pipeline schedule run --yes` | 쓰기 (되돌릴 수 있음 — `pipeline_cancel`, 2026-10-24 신설) |
| `pipeline_schedule_delete` | — | **항상 거부** (CLI에도 삭제 명령 없음 — 웹 UI Build › Pipeline schedules) |
| `project_ci_view`/`update` | `project ci view`/`update` | 읽기/쓰기 (되돌릴 수 있음 — `ci_pipeline_variables_minimum_override_role` 등, 2026-10-24 신설) |
| `pipeline_create` | `pipeline create --yes` | 쓰기 (되돌릴 수 있음 — `pipeline_cancel`. `inputs`는 JSON 객체 → `--input-json`으로 형 유지, 2026-11-03 신설) |
| `project_trigger_list`/`create` | `project trigger list`/`create --out` | 읽기/쓰기 (토큰은 `out` 파일에만, 응답에 없음 — 2026-10-26 신설) |
| `project_variable_list`/`set` | `project variable list`/`set` | 읽기/쓰기 (값은 응답에 없음, 시크릿은 `value_file` — 2026-10-26 신설) |
| `project_trigger_delete`·`project_variable_delete` | — | **항상 거부** (웹 UI Settings › CI/CD) |
| `comment_list` | `comment list` | 읽기 |
| `comment_create` | `comment create` | 쓰기 (`--body` 필수화) |
| `comment_update` | `comment update` | 쓰기 (`--body` 필수화) |
| `discussion_list` | `discussion list` | 읽기 |
| `discussion_create` | `discussion create` | 쓰기 |
| `discussion_resolve` | `discussion resolve` | 쓰기 |
| `project_list` | `project list` | 읽기 |
| `project_view` | `project view` | 읽기 |
| `group_list` | `group list` | 읽기 |
| `file_get` | `file get` | 읽기 |
| `issue_list` | `issue list` | 읽기 |
| `issue_view` | `issue view` | 읽기 |
| `issue_create` | `issue create` | 쓰기 |
| `issue_update` | `issue update` | 쓰기 |
| `issue_close` | `issue close` | 쓰기 (되돌릴 수 있음 — `issue_reopen`) |
| `issue_reopen` | `issue reopen` | 쓰기 |
| `issue_comment_list` | `issue comment list` | 읽기 |
| `issue_comment_create` | `issue comment create` | 쓰기 (`--body` 필수화) |
| `issue_comment_update` | `issue comment update` | 쓰기 (`--body` 필수화) |
| `label_list` | `label list` | 읽기 |
| `label_view` | `label view` | 읽기 |
| `label_create` | `label create` | 쓰기 |
| `label_update` | `label update` | 쓰기 |
| `mr_time_get` / `issue_time_get` | `mr time get` / `issue time get` | 읽기 (2026-07-26 신설) |
| `mr_time_estimate` / `issue_time_estimate` | `mr time estimate` / `issue time estimate` | 쓰기 (되돌릴 수 있음 — `*_time_reset_estimate`, 2026-07-26) |
| `mr_time_reset_estimate` / `issue_time_reset_estimate` | `mr time reset-estimate` / `issue time reset-estimate` | 쓰기 (되돌릴 수 있음, 2026-07-26) |
| `mr_time_spend` / `issue_time_spend` | `mr time spend` / `issue time spend` | 쓰기 (되돌릴 수 있음 — `*_time_reset_spend`, 2026-07-26) |
| `mr_time_reset_spend` / `issue_time_reset_spend` | `mr time reset-spend` / `issue time reset-spend` | 쓰기 (되돌릴 수 있음, 2026-07-26) |
| `mr_events` / `issue_events` | `mr events` / `issue events` | 읽기 (라벨/상태/마일스톤 변경 이력, 2026-07-26 신설) |
| `milestone_list` / `milestone_view` | `milestone list` / `view` | 읽기 (2026-07-26 신설) |
| `milestone_create` | `milestone create` | 쓰기 (파괴적이지 않음, 2026-07-26) |
| `milestone_update` | `milestone update` | 쓰기 (`state=close`로 닫기, delete 없음, 2026-07-26) |
| `search_issues` / `search_mrs` / `search_commits` / `search_projects` | `search issues`/`mrs`/`commits`/`projects` | 읽기 (2026-07-26 신설) |
| `commit_list` / `commit_view` / `commit_compare` | `commit list`/`view`/`compare` | 읽기 (2026-07-26 신설) |
| `commit_comment_list` | `commit comment list` | 읽기 (2026-07-26) |
| `commit_comment_create` | `commit comment create` | 쓰기 (delete 없음, 2026-07-26) |
| `commit_status_list` | `commit status list` | 읽기 (2026-07-26) |
| `commit_status_set` | `commit status set` | 쓰기 (같은 name/context 재호출 시 덮어씀, 코드에는 영향 없음, 2026-07-26) |
| `release_list` / `release_view` | `release list` / `view` | 읽기 (2026-07-26 신설) |
| `release_create` | `release create` | 쓰기 (⚠️ tag가 없으면 `--ref` 기준 태그 자동 생성 부작용, 2026-07-26 — 아래 참고) |
| `release_update` | `release update` | 쓰기 (이름/설명만 변경, delete 없음, 2026-07-26) |
| `file_tree` | `file tree` | 읽기 (2026-07-26 신설) |
| `project_delete` | `project delete` | **항상 거부** (`RegisterRefusedTool`) |
| `group_delete` | `group delete` | **항상 거부** |
| `mr_delete` | `mr delete` | **항상 거부** (`mr_close` 사용 권장) |
| `comment_delete` | `comment delete` | **항상 거부** |
| `discussion_delete` | `discussion delete` | **항상 거부** |
| `label_delete` | `label delete` | **항상 거부** (CLI 자체도 이미 거부하지만 MCP도 별도 등록) |

제외: `project create/update`, `group create/update` — 파괴적이거나 관리자 권한 성격. `issue`에는 CLI 자체에 delete 명령이 없어 대응 툴도 없다. 삭제류는 제외가 아니라 위처럼 항상-거부 툴로 등록한다 (아래 "삭제 명령 처리" 참고).

**호스트 여럿 — `profile` 입력(2026-10-10)**: 모든 gitlab-mcp 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `gitlab-cli --profile <이름>`으로 넘긴다(생략하면 기본 프로필). 툴마다 반복하지 않고 입력 구조체가 `climcp.ProfileInput`을 임베드하면 `pkg/climcp`의 `Register*CLITool`이 한 곳에서 맨 앞에 붙인다(마지막 위치 인자인 임시 파일 경로를 건드리지 않으려고 앞에 둔다). `profile_list`가 `config profile list`를 감싸 호스트를 고르게 한다. 계획: [20261010-multi-host-profile.md](tasks/20261010-multi-host-profile.md).

**`mr_merge`: 제외(2026-07-13) → 포함(2026-08-23).** 처음에는 제외했다 — GitLab에 병합 취소 API가 없어 GitLab MR 상태 자체를 되돌릴 수 없고, `--agent` 모드가 CLI의 확인 프롬프트를 항상 생략하는 구조상 AI가 확인 없이 실행하게 되는 유일한 되돌리기-어려운 쓰기 명령이라 사용자와 별도로 논의한 결과였다(사용자 확인, 2026-07-13). 그 문단이 "필요해지면 별도 작업으로 재검토한다"로 끝났고, **2026-08-23에 재검토해 사용자 승인으로 포함으로 전환했다**([작업](work-20260823-gitlab-mcp-mr-merge.md)).

**전환 근거: "되돌릴 수 없다"를 위험으로 등급화한 것이 과했다**(사용자 지적, 2026-08-23). 이 문서가 이미 쓰는 판단 기준은 "**코드·히스토리를 파괴하는가**"다(위 `release_create` 문단의 "강제 push/force-delete류와 다름"). 그 기준으로 보면 병합은 위험하지 않다.

- **병합은 커밋을 추가한다.** revert 커밋으로 코드 효과를 되돌릴 수 있고, 히스토리가 사라지지 않는다. GitLab MR 레코드가 `merged`로 남는 것은 장부상 사실이지 손실이 아니다 — 되돌릴 수 없는 것은 **MR 오브젝트의 상태**이고, 실제로 지켜야 할 대상인 **코드**는 되돌릴 수 있다.
- **병합이 배포로 이어지지 않는다.** 태그 기반 버전 체계에서 `main` push는 검증 전용 빌드만 돌고 `publish`/`deploy`는 예외 없이 수동 승인이다(`frefins-gradle-plugin`의 `design-version-tagging.md` 원칙 3·7). 병합 자체가 운영에 닿는 경로가 없다.
- 따라서 `mr_merge`는 **`mr_close`·`pipeline_retry`와 같은 보통의 쓰기 등급**이다. 별도 위험 등급을 만들지 않는다.

**그래도 Description에 "사용자가 요청했을 때만 병합한다"를 남긴다 — 근거는 위험이 아니라 권한이다.** 코드가 병합될 준비가 됐는지는 리뷰어의 판단이고 AI가 대신 정할 일이 아니다. 리뷰·승인 흐름의 다음 단계로 추론해 자동으로 부르지 않게 하려는 것이며, 파괴적이라서 막는 것이 아니다.

`--yes`는 항상 붙인다 — `--agent`가 이미 프롬프트를 생략하므로 중복 안전장치이며 `mr_close`·`pr_merge`와 같은 패턴이다.

선례는 `github-mcp`의 `pr_merge`다. 2026-07-13에 같은 상황에서 판단이 갈렸다가(GitHub은 포함, GitLab은 제외) 이번에 같은 쪽으로 정리됐다. **다만 `pr_merge`의 Description은 아직 `IRREVERSIBLE` 경고 형태로 남아 있다** — 위 판단을 적용하면 함께 정리할 대상이다(별도 작업).

**`pipeline_retry`/`pipeline_cancel`/`pipeline_job_retry`/`pipeline_job_cancel`을 `mr_merge` 수준의 별도 논의 없이 포함한 이유(2026-07-22)**: 당시 `mr_merge`가 제외돼 있던 근거는 "GitLab에 병합을 되돌리는 API가 없다"는 점이었다(`mr_merge` 자체는 2026-08-23에 포함으로 전환됐다 — 위 문단 참고. 아래 판단의 논리는 그대로 유효하다). 재시도/취소는 정반대다 — `RetryJob`으로 취소를, `CancelJob`으로 실행 중인 재시도를 서로 되돌릴 수 있어(`go-integrations-sdk/docs/design.md`의 "비자명한 설계 결정" 참고, 취소가 위험하지 않다는 판단이 SDK 세션에서 사용자 확인을 거쳐 확정됨) `mr_close`/`issue_close`(되돌릴 수 있는 쓰기, 바로 포함)와 같은 등급이다. 파이프라인 장애 대응 중 이 기능들이 없어 GitLab REST API를 curl로 직접 우회하고 있었다는 실사용 필요성도 확인됐다.

**`pipeline_job_play`를 뒤늦게 추가함(2026-09-10)**: 사용자가 이 서비스로 파이프라인을 확인하던 중 "GitLab에 play는 없냐"고 물어 조사한 결과, SDK(`pkg/gitlab.PlayJob`, 2026-08-09 — `RetryJob`/`CancelJob`/`GetJobTrace`와 같은 시점에 추가됨)에는 이미 있는데 `gitlab-cli`가 그중 3개만 커맨드로 옮기고 `PlayJob`만 누락한 채 방치돼 있었다는 게 드러났다. `pipeline_job_retry`/`pipeline_job_cancel`과 똑같은 등급(되돌릴 수 있는 쓰기 — `play`로 실행한 job은 `pipeline_job_cancel`로 취소 가능)이라 별도 논의 없이 포함했다. SDK 버전은 이미 최신이라 `gitlab-cli`에 커맨드만 추가하고(`pipeline job play`) 이 서비스에 툴만 등록하면 됐다.

**SDK 기능 확장에 맞춰 32개 툴을 일괄 추가함(2026-07-26)**: MR 리뷰어 지정 이슈를 계기로 SDK(`pkg/gitlab v0.11.0`) → `gitlab-cli`(`v0.3.0`) → `gitlab-mcp` 순서로 마일스톤/전역 검색/시간 추적/커밋/변경 이력/저장소 트리/Releases를 추가했다. 대부분은 읽기 전용이거나 `mr_close`/`pipeline_retry`류와 같은 등급(되돌릴 수 있는 쓰기)이라 개별 논의 없이 포함했다. `release_create`만 예외적으로 짚어둔다 — tag가 없으면 `--ref` 기준으로 태그를 자동 생성하는 부작용이 있지만(SDK `CreateReleaseInput` doc comment 참고), 당시 `mr_merge`가 제외돼 있던 이유("GitLab에 되돌리는 API가 없음")와 다르다: 릴리스 자체는 재호출로 갱신 가능하고, 자동 생성된 태그도 저장소에 남아있는 참조일 뿐 코드·히스토리를 파괴하지 않는다(강제 push/force-delete류와 다름). 그래서 `mr_merge`와 달리 별도 사용자 논의 없이 포함하되, Description에 부작용을 명시해 AI가 tag 존재 여부를 먼저 확인하도록 유도한다.

### dooray-mcp

| 툴 | CLI 명령 | 비고 |
|---|---|---|
| `project_list` | `project list` | 읽기 |
| `project_get` | `project get` | 읽기 |
| `post_list` | `post list` | 읽기 |
| `post_get` | `post get` | 읽기 |
| `post_children` | `post children` | 읽기 (직접 하위 업무만 조회) |
| `post_create` | `post create` | 쓰기 (임시 마크다운 파일 사용) |
| `post_update` | `post update` | 쓰기 (임시 마크다운 파일 사용) |
| `post_done` | `post done` | 쓰기 |
| `post_workflow` | `post workflow` | 쓰기 |
| `post_comment_list` | `post comment list` | 읽기 |
| `post_comment_get` | `post comment get` | 읽기 |
| `post_comment_create` | `post comment create` | 쓰기 (`--body` 필수화) |
| `wiki_list` | `wiki list` | 읽기 |
| `wiki_get` | `wiki get` | 읽기 |
| `wiki_create` | `wiki create` | 쓰기 (임시 마크다운 파일 사용) |
| `wiki_update` | `wiki update` | 쓰기 (임시 마크다운 파일 사용) |
| `wiki_comment_list` | `wiki comment list` | 읽기 |
| `wiki_comment_get` | `wiki comment get` | 읽기 |
| `wiki_comment_create` | `wiki comment create` | 쓰기 (`--body` 필수화) |
| `messenger_send` | `messenger send` | 쓰기 (채널에 실제 메시지 발송, 되돌리기 어려움) |
| `messenger_dm` | `messenger dm` | 쓰기 (1:1 메시지 실제 발송, 되돌리기 어려움) |
| `messenger_channel_list` | `messenger channel list` | 읽기 |
| `messenger_channel_members` | `messenger channel members` | 읽기 |
| `profile_list` | `config profile list` | 읽기. 프로필 이름·호스트·기본 여부(토큰 없음) |
| `member_me` | `member me` | 읽기 (일반 토큰, Admin API 불필요) |
| `member_project_list` | `member project-list` | 읽기 (담당자·참조자 ID 탐색) |
| `member_search` | `member search` | 읽기 (일반 토큰, 이름 부분 일치·이메일·사용자 ID로 organizationMemberId 탐색 — 메신저 DM 대상 찾기) |
| `tag_list` | `tag list` | 읽기 (태그/그룹 ID 조회 경로 — `post_tag_set`/`tag_get`/`tag_group_update`가 필요로 함) |
| `tag_get` | `tag get` | 읽기 |
| `tag_create` | `tag create` | 쓰기 |
| `tag_group_update` | `tag group update` | 쓰기 (태그 그룹의 mandatory/selectOne만 변경 가능 — 이름/색상은 API 자체에 수정 기능 없음) |
| `post_tag_set` | `post tag set` | 쓰기 (지정한 태그 목록으로 전체 교체 — API가 부분 추가/제거를 지원하지 않음) |
| `workflow_list` | `workflow list` | 읽기 (워크플로 ID 조회 경로 — `post_workflow`가 필요로 함) |
| `milestone_list` | `milestone list` | 읽기 (단계 ID 탐색) |
| `milestone_get` | `milestone get` | 읽기 |
| `milestone_create` | `milestone create` | 쓰기 |
| `milestone_update` | `milestone update` | 쓰기 |
| `drive_list` | `drive list` | 읽기 |
| `drive_get` | `drive get` | 읽기 |
| `drive_changes` | `drive changes` | 읽기 (폴링용 커서 조회) |
| `drive_file_list` | `drive file list` | 읽기 |
| `drive_file_get` | `drive file get` | 읽기 |
| `drive_file_upload` | `drive file upload` | 쓰기 (`content_base64` + 임시 파일, `RegisterCLIToolWithNamedFile`) |
| `drive_file_download` | `drive file download` | 읽기 (`RegisterCLIToolWithOutputFile`, 응답에 `content_base64` 포함) |
| `drive_file_update` | `drive file update` | 쓰기 (새 버전 업로드, `RegisterCLIToolWithNamedFile`) |
| `drive_file_rename` | `drive file rename` | 쓰기 |
| `drive_file_copy` | `drive file copy` | 쓰기 (되돌릴 수 있음 — 원본은 그대로 남음) |
| `drive_file_move` | `drive file move` | 쓰기 (`trash` 이동 포함, 되돌릴 수 있음 — 삭제 아님) |
| `drive_folder_create` | `drive folder create` | 쓰기 |
| `drive_shared_link_create` | `drive shared-link create` | 쓰기 |
| `drive_shared_link_list` | `drive shared-link list` | 읽기 |
| `drive_shared_link_get` | `drive shared-link get` | 읽기 |
| `drive_shared_link_update` | `drive shared-link update` | 쓰기 |
| `post_delete` | `post delete` | **항상 거부** (`post_done` 사용 권장) |
| `post_comment_delete` | `post comment delete` | **항상 거부** |
| `wiki_delete` | `wiki delete` | **항상 거부** |
| `wiki_comment_delete` | `wiki comment delete` | **항상 거부** |
| `tag_delete` | `tag delete` | **항상 거부** |
| `drive_file_delete`(영구삭제) | *(CLI 명령 자체 없음)* | **항상 거부** — `drive_file_move`(`destination_folder_id: "trash"`) 사용 권장 |
| `drive_shared_link_delete` | *(CLI 명령 자체 없음)* | **항상 거부** |

`project_list`/`project_get`, `post_comment_get`, `wiki_comment_get`, `member_me`는 최초 화이트리스트에서 빠졌던 읽기 전용 명령이다 — 사용자가 실제 사용 중 "왜 읽기가 없냐"고 지적해 `go-dooray-cli/README.md`의 전체 커맨드 표를 다시 대조해 추가했다 (2026-07-08). `member_me`는 `member` 카테고리를 통째로 "관리자 권한"이라 제외했던 기존 사유가 잘못 적용된 사례였다 — README에 "Admin API 불필요"라고 명시돼 있다.

**`tag list`/`get`/`create`/`group update`, `post tag set`를 뒤늦게 추가함(2026-07-16)**: 최초 화이트리스트 확정 때 "별도 논의 없었다"는 이유만으로 범위 밖에 뒀는데, 실사용 중 `post_list`/`post_get`이 `tags` 필터·워크플로 이름은 보여주면서 정작 그 값을 조회할 방법이 없다는 게 드러나 뒤늦게 채워 넣었다(`member_me`가 잘못된 사유로 빠졌던 것과 같은 종류의 공백 — 사용자 확인). SDK(`go-integrations-sdk/pkg/dooray/tag.go`)와 `go-dooray-cli`(`internal/cli/tag/`, `internal/cli/post/tag.go`)엔 이미 구현돼 있어 `dooray-mcp`에 툴 등록만 추가하면 됐다. `tag update`(이름/색상 변경)는 CLI 자체가 API 미지원으로 항상 거부하는 스텁이라 `project update`와 동일하게 노출하지 않았다 — "삭제가 아닌 항상-거부 CLI 스텁"은 `RegisterRefusedTool`로 노출하지 않는 기존 판단(project update/tag update 제외 근거)을 그대로 유지한다.

**`member_search`를 추가함(2026-10-08)**: 메신저 DM이 organizationMemberId만 받는데 이름으로 찾을 길이 없어 "이름으로 보내"가 막혔다. Admin API 없이 일반 토큰의 `GET /common/v1/members`(필터 필수)로 SDK `SearchMembers` → CLI `member search` → 이 툴 순서로 채웠다. 같은 김에 `messenger_channel_members`는 이름·이메일을 기본으로 싣고, `messenger_channel_list`는 `with_names`일 때만 direct 채널 상대 이름을 붙인다(채널 수만큼 조회가 늘어서). 부서는 일반 API로 얻지 않는다. 경위는 `docs/tasks/20261008-dooray-member-search.md`.

제외: `member list`/`member get`·`organization list`(Admin API 필요), `cache clear`, `project create`, `project update`/`tag update`(CLI가 항상 거부, 삭제류가 아니므로 굳이 노출하지 않음) — 관리자 권한 또는 API 미지원 스텁. `messenger`·`project_list`/`get`·`*_comment_get`·`member_me`는 애초 화이트리스트 확정 시 범위 밖이었다가 이후 사용자 지적으로 추가했다. 삭제류(`post_delete` 등)는 제외가 아니라 항상-거부 툴로 등록한다.

**`workflow_list`를 추가함(2026-07-16)**: `post_workflow`는 처음부터 있었지만 그 `workflow_id`를 조회할 방법이 SDK/CLI/MCP 어디에도 없었다 — 태그 공백과 증상은 같지만(`post_get`/`post_list`가 이름만 보여주고 ID를 조회할 방법이 없었음) 원인은 다르다. 태그는 SDK/CLI에 이미 구현이 있었던 반면, 워크플로는 SDK 자체에 조회 함수가 없어 `go-integrations-sdk`(`pkg/dooray/workflow.go`, `ListWorkflows`, `v0.3.0`) → `go-dooray-cli`(`workflow list`, `v0.2.0`) → 이 저장소 순서로 3개 저장소를 모두 고쳐야 했다. `post_workflow`/`post_get`/`post_list`의 `Description`에도 `workflow_list`를 먼저 호출하라는 안내를 추가했다.

**토큰(사용자) 여럿 — `profile` 입력(2026-10-14)**: 모든 dooray-mcp 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `dooray-cli --profile <이름>`으로 넘긴다(생략하면 붙지 않아 기존과 동일). gitlab-mcp와 같은 `climcp.ProfileInput` 임베드 방식이고 `profile_list`가 `config profile list`를 감싼다. 쓰기 툴은 토큰 주인 이름으로 나가므로 툴 설명이 `member_me`로 확인하라고 안내한다. 계획: [20261014-dooray-profile.md](tasks/20261014-dooray-profile.md).

**드라이브(Drive) 16개 툴 + 항상-거부 2개를 추가함(2026-09-08)**: 사용자가 두레이 드라이브 연동을 SDK/CLI/MCP 세 저장소 모두에 요청해, `go-integrations-sdk`(`pkg/dooray/drive.go`) → `go-dooray-cli`(`drive`/`drive file`/`drive folder`/`drive shared-link`) → 이 저장소 순서로 구현했다. `drive_file_upload`/`drive_file_update`/`drive_file_download`는 위 "바이너리 파일 기반 명령" 절의 신규 헬퍼(`RunWithNamedFile`/`RunWithOutputFile`)를 쓴다. `drive_file_delete`(영구삭제)/`drive_shared_link_delete`는 대응하는 CLI 명령 자체가 없다(SDK가 정책상 제공하지 않아 CLI도 커맨드를 안 만듦) — 그래도 `kafka-mcp`의 `topic_delete`(CLI에 삭제 커맨드가 없어도 삭제 요청이 실제로 들어올 개연성이 높아 항상-거부 스텁을 둔 사례)와 같은 이유로 두 툴 다 화이트리스트에 올리고 `RegisterRefusedTool`로 등록했다. SDK가 아직 실 토큰으로 검증되지 않아(`go-integrations-sdk/docs/tasks/20260908-dooray-drive-sdk.md`의 "오픈 이슈") 이 세 저장소 모두 실 API 호출 검증은 남아 있다.

**업무 기능을 확장함(2026-07-26)**: 담당자·참조자 지정, 일정
메타데이터, 공식 목록 필터 전체, 단계 관리와 상·하위 조회를 SDK → CLI
→ MCP 순서로 추가했다. `member_project_list`와 `milestone_list`가 쓰기
tool에 필요한 ID 탐색 경로다. 첨부파일 목록·다운로드, 업무 템플릿,
프로젝트 간 이동, 상위·하위 관계 설정·변경은 의도적으로 노출하지 않았다.

### git-mcp

`git-cli`는 pass-through 특성상 임의 git 명령을 그대로 받는 "범용 pass-through 툴"은 만들지 않는다 — 안전이 확인된 명령만 각각 별도 툴로 노출한다.

| 툴 | git-cli 호출 | 비고 |
|---|---|---|
| `repo_status` | `--baseDir <dir> status` | 읽기 |
| `repo_log` | `--baseDir <dir> log --oneline -n <limit>` | 읽기 |
| `repo_diff` | `--baseDir <dir> diff [--staged]` | 읽기 |
| `repo_branch_list` | `--baseDir <dir> branch [-a]` | 읽기 |
| `repo_remote_list` | `--baseDir <dir> remote -v` | 읽기 |
| `repo_fetch` | `--baseDir <dir> fetch` | 쓰기 (로컬 상태 변경 없음) |
| `repo_pull` | `--baseDir <dir> pull` | 쓰기 (되돌릴 수 있음) |
| `repo_checkout` | `--baseDir <dir> checkout <branch>` | 쓰기 (기존 브랜치 전환만, `-b` 신규 생성은 범위 밖) |
| `repo_clone` | `clone [--config <path>] [--group <name>]` | 쓰기 (설정 파일 기반 일괄 clone) |
| `repo_reset_hard` | `reset --hard` | **항상 거부** |
| `repo_clean_force` | `clean -f` | **항상 거부** |
| `repo_push_force` | `push --force`/`--force-with-lease` | **항상 거부** |
| `repo_push_delete` | `push --delete`/`push :<branch>` | **항상 거부** |

제외: 임의 git 명령을 받는 범용 pass-through 툴, `checkout -b`(브랜치 생성), 일반 `push`(여러 저장소에 한 번에 실제 push가 나가는 파급력을 고려해 이번 범위는 "읽기 + 안전한 쓰기"까지로 한정 — 사용자 결정, 2026-07-13). `git-cli` 자체는 `reset --hard`/`clean -f`/`push --force`·`--delete`를 보호 브랜치(`main`/`master`/`develop`)에서만 차단하지만, MCP 쪽은 브랜치와 무관하게 4개 전부 `RegisterRefusedTool`로 항상 거부한다 — 여러 저장소를 한 번에 다루는 도구에서 AI가 판단을 잘못했을 때의 파급력이 사람이 저장소 하나에서 직접 실행하는 경우보다 크기 때문이다.

### git-mcp: 저장소별 결과 배열

gitlab-mcp/dooray-mcp의 툴은 API 호출 1번 = 결과 1개라 `data`가 단일 객체다. git-mcp는 `git-cli` 한 번의 호출이 여러 저장소를 순회하므로 `data`가 **저장소별 결과 배열**이다:

```json
{
  "status": "success",
  "data": [
    { "repo": "project-a", "success": true, "stdout": "..." },
    { "repo": "project-b", "success": false, "stderr": "..." },
    { "repo": "project-c", "success": false, "blocked": true, "blocked_branch": "main", "stderr": "..." }
  ],
  "meta": { "total": 3 }
}
```

`pkg/climcp.Run()`은 envelope의 `status`가 `"error"`일 때만 실패로 취급하고 `data`를 버린다 — 이 동작은 수정하지 않았다. 대신 `git-cli` 쪽에서 **저장소 일부의 실패를 envelope 전체의 실패로 승격시키지 않도록** 설계했다(`go-git-cli`의 `docs/design.md` "AI 에이전트 모드" 참고). 즉 git-mcp 툴을 호출하는 AI는 `IsError`뿐 아니라 `data[].success`/`data[].blocked` 필드도 함께 확인해야 개별 저장소의 실제 결과를 알 수 있다 — 각 툴의 `Description`에 이 점을 명시했다.

### github-mcp

`github-cli`는 gitlab-cli/dooray-cli와 동일하게 API 호출 1번 = 결과 1개 구조라 화이트리스트도 같은 원칙(읽기 전부 노출, 안전한 쓰기 노출, 삭제류는 항상-거부 툴로 등록)을 그대로 따른다. 아래 3개는 gitlab-mcp가 대응 명령을 제외했던 판단과 달리 **사용자 확인을 거쳐 포함**했다(2026-07-13):

- `pr_merge` — GitHub도 병합 취소 API가 없어 되돌릴 수 없지만(`mr_merge`와 동일한 상황), 포함하기로 결정. `--yes`를 항상 붙여 확인 프롬프트를 건너뛴다(`--agent`가 이미 생략하므로 중복 안전장치, gitlab-mcp의 `mr_close` 패턴과 동일).
- `repo_create`/`repo_update` — webhook·protected_branches drift 재적용 부수효과가 있지만(`project_create`/`update` 제외 판단과 유사한 상황) 포함.
- `webhook_apply` — 저장소에 실제 webhook을 등록하는 쓰기지만 포함.

**`repo_create`/`repo_update`는 코드 변경 없이 Actions Secrets 지원까지 자동으로 이어받는다(2026-07-13)**: `go-github-cli`가 `repo.secrets` config를 `applyExtras`로 반영하도록 바뀌면(`go-github-cli/docs/work-20260713-3.md`), `github-mcp`는 그 CLI를 서브프로세스로 그대로 호출할 뿐이라 별도 MCP 코드 수정 없이 동일하게 동작한다 — `go-gitlab-cli`의 `project.variables`(같은 날 신설)도 같은 이유로 `gitlab-mcp` 코드 변경이 필요 없지만, `gitlab-mcp`는 애초에 `project_create`/`project_update` 툴 자체를 노출하지 않아(위 "제외" 참고) 이 기능을 MCP로 호출할 경로가 없다 — 필요해지면 `project_create`/`update` 노출 여부부터 별도로 재검토해야 한다.

| 툴 | github-cli 호출 | 비고 |
|---|---|---|
| `repo_list` | `repo list` | 읽기 |
| `repo_view` | `repo view` | 읽기 |
| `repo_create` | `repo create` | 쓰기 (webhook/브랜치 보호/Actions Secret 재적용 부수효과) |
| `repo_update` | `repo update` | 쓰기 (webhook/브랜치 보호/Actions Secret 재적용 부수효과) |
| `issue_list`/`view` | `issue list`/`view` | 읽기 |
| `issue_create`/`update` | `issue create`/`update` | 쓰기 |
| `issue_close`/`reopen` | `issue close`/`reopen` | 쓰기 (서로 되돌릴 수 있음) |
| `issue_comment_list` | `issue comment list` | 읽기 |
| `issue_comment_create`/`update` | `issue comment create`/`update` | 쓰기 (`--body` 필수화) |
| `pr_list`/`view`/`diff` | `pr list`/`view`/`diff` | 읽기 |
| `pr_create`/`update` | `pr create`/`update` | 쓰기 |
| `pr_close`/`reopen` | `pr close`/`reopen` | 쓰기 (서로 되돌릴 수 있음) |
| `pr_merge` | `pr merge` | 쓰기 (**되돌릴 수 없음**, `--yes` 항상 부착) |
| `pr_comment_list` | `pr comment list` | 읽기 |
| `pr_comment_create`/`update` | `pr comment create`/`update` | 쓰기 (`--body` 필수화) |
| `pr_review_list` | `pr review list` | 읽기 |
| `pr_review_create` | `pr review create` | 쓰기 (`--event` 필수, `--comment path:line:body` 반복 지정) |
| `label_list`/`view` | `label list`/`view` | 읽기 |
| `label_create`/`update` | `label create`/`update` | 쓰기 |
| `webhook_apply` | `webhook apply` | 쓰기 (실제 webhook 등록, URL 기준 중복 스킵) |
| `file_get` | `file get` | 읽기 |
| `workflow_list` | `workflow list` | 읽기 |
| `run_list`/`view` | `run list`/`view` | 읽기 |
| `run_jobs` | `run job list` | 읽기 (2026-07-22, CLI가 `run jobs`에서 이동) |
| `run_job` | `run job view` | 읽기 (2026-07-22, CLI가 `run job <id>`에서 이동) |
| `run_rerun` | `run rerun` | 쓰기 (되돌릴 수 있음 — `run_cancel`, 2026-07-22 신설) |
| `run_cancel` | `run cancel` | 쓰기 (되돌릴 수 있음 — `run_rerun`, 2026-07-22 신설) |
| `run_job_rerun` | `run job rerun` | 쓰기 (되돌릴 수 있음, 2026-07-22 신설) |
| `run_job_log` | `run job log` | 읽기 (job 실패 로그, 2026-07-22 신설. CLI가 URL을 직접 GET해 내용을 반환) |
| `workflow_enable`/`disable` | `workflow enable`/`disable` | 쓰기 (서로 되돌림, 2026-10-24 신설) |
| `workflow_run` | `workflow run --ref --yes` | 쓰기 (되돌릴 수 있음 — `run_cancel`, inputs는 `--input KEY=VALUE`, 2026-10-24 신설) |
| `variable_list`/`get` | `variable list`/`get` | 읽기 (Actions 저장소 변수, 2026-10-24 신설) |
| `variable_set` | `variable set` | 쓰기 (되돌릴 수 있음 — 생성·수정 겸용 upsert, 2026-10-24 신설) |
| `variable_delete` | — | **항상 거부** (CLI에는 `variable delete`가 있지만 감싸지 않음 — Settings › Secrets and variables › Actions) |
| `actions_permission_view`/`update` | `actions permission view`/`update` | 읽기/쓰기 (되돌릴 수 있음, 2026-10-24 신설) |
| `profile_list` | `config profile list` | 읽기. 프로필 이름·호스트·기본 여부(토큰 없음) |
| `repo_delete` | `repo delete` | **항상 거부** (CLI 자체도 이미 거부) |
| `label_delete` | `label delete` | **항상 거부** (CLI 자체도 이미 거부) |

제외: `pr_delete`/`issue_delete`/`issue_comment_delete`/`pr_comment_delete` — CLI 자체에 명령이 없다(GitHub API에 애초에 이슈/PR 삭제 엔드포인트가 없거나 SDK가 감싸지 않음). `pr review resolve`에 대응하는 것도 없다 — GitHub가 GraphQL로만 지원해 `go-github-cli`가 아직 감싸지 않았다(`go-github-cli/docs/design.md` "현재 구현 한계" 참고).

**`run_rerun`/`run_cancel`/`run_job_rerun`을 별도 논의 없이 포함한 이유(2026-07-22)**: `gitlab-mcp`의 `pipeline_retry`/`pipeline_cancel`(위 참고)과 동일한 근거 — 재시도로 취소를, 취소로 실행 중이던 재시도를 서로 되돌릴 수 있어 `pr_merge`(되돌릴 수 없어 별도 논의)와 다른 등급이다. `run_job_log`는 SDK(`pkg/github`)가 presigned URL만 반환하는 것과 달리 CLI가 그 URL을 직접 GET해 로그 내용을 반환하므로, `pipeline_job_trace`와 동일하게 순수 읽기 툴로 분류한다.

**계정·Enterprise 호스트 여럿 — `profile` 입력(2026-10-18)**: 모든 github-mcp 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `github-cli --profile <이름>`으로 넘긴다(생략하면 붙지 않아 기존과 동일). 프로필의 `host`(GitHub Enterprise)는 CLI가 SDK baseURL로 넘기므로 MCP는 이름만 전달한다. gitlab-mcp·dooray-mcp·grafana-mcp·kafka-mcp·ga4-mcp·slack-mcp와 같은 `climcp.ProfileInput` 임베드 방식이고 `profile_list`가 `config profile list`를 감싼다. 프로필 지원 `github-cli`(v0.3.0 이상)가 필요하다. 계획: [20261017-multi-profile-extension.md](tasks/20261017-multi-profile-extension.md).

### grafana-mcp

`grafana-cli`는 내부 SDK(`go-integrations-sdk/pkg/grafana`)가 조회 전용이라, CLI 자체에 생성·수정·삭제 명령이 원천적으로 없다 — `gitlab-mcp`의 `mr_delete`처럼 "CLI 명령은 있지만 항상 거부"하는 스텁조차 만들 근거가 없다(호출할 SDK 함수 자체가 없음, `go-grafana-cli/docs/design.md` "비자명한 설계 결정" 참고). 그래서 화이트리스트도 다른 넷과 달리 삭제류 절이 없다 — 노출 툴 전부가 읽기다.

**2026-08-23 확장:** Prometheus/Alerting/Annotations/Tempo 조회 18개 추가(10개 → 28개). 조회 전용 방침은 그대로다. Incidents·OnCall·Sift·Pyroscope는 이 Grafana 인스턴스에 플러그인·데이터소스가 없어 범위에서 뺐다(2026-08-23 확인, `docs/features/grafana-mcp.md` 참고).

| 툴 | grafana-cli 호출 | 비고 |
|---|---|---|
| `dashboard_list` | `dashboard list` | 읽기 |
| `dashboard_view` | `dashboard view` | 읽기 (agent 모드는 항상 전체 JSON 모델 반환) |
| `folder_list` | `folder list` | 읽기 |
| `folder_view` | `folder view` | 읽기 |
| `datasource_list` | `datasource list` | 읽기 |
| `datasource_view` | `datasource view` | 읽기 (자격증명 미포함 — Grafana API가 `secureJsonData`를 응답에서 제외) |
| `loki_query_range` | `loki query-range` | 읽기 |
| `loki_query` | `loki query` | 읽기 |
| `loki_labels` | `loki labels` | 읽기 |
| `loki_label_values` | `loki label-values` | 읽기 |
| `prometheus_query` | `prometheus query` | 읽기 |
| `prometheus_query_range` | `prometheus query-range` | 읽기 |
| `prometheus_metrics` | `prometheus metrics` | 읽기 |
| `prometheus_labels` | `prometheus labels` | 읽기 |
| `prometheus_label_values` | `prometheus label-values` | 읽기 |
| `prometheus_metadata` | `prometheus metadata` | 읽기 |
| `prometheus_series` | `prometheus series` | 읽기 |
| `alert_rule_list` | `alert rule list` | 읽기 |
| `alert_rule_view` | `alert rule view` | 읽기 |
| `alert_contact_point_list` | `alert contact-point list` | 읽기 (민감한 설정값은 SDK 단계에서 마스킹) |
| `alert_policy_view` | `alert policy view` | 읽기 |
| `alert_firing` | `alert firing` | 읽기 |
| `annotation_list` | `annotation list` | 읽기 |
| `annotation_tags` | `annotation tags` | 읽기 |
| `tempo_search` | `tempo search` | 읽기 |
| `tempo_trace_view` | `tempo trace view` | 읽기 |
| `tempo_tags` | `tempo tags` | 읽기 |
| `tempo_tag_values` | `tempo tag-values` | 읽기 |
| `profile_list` | `config profile list` | 읽기. 프로필 이름·호스트·기본 여부(토큰 없음) |

제외: `config init` — Grafana 호스트/토큰을 저장하는 명령이라 사람이 로컬에서 직접 해야 한다(다른 넷의 CLI 설정류 서브커맨드를 노출하지 않는 것과 동일 원칙). Incidents/OnCall/Sift/Pyroscope 관련 툴 — 플러그인·데이터소스가 이 환경에 없다.

**인스턴스·조직 여럿 — `profile` 입력(2026-10-18)**: 모든 grafana-mcp 툴이 선택 입력 `profile`을 받아 `grafana-cli --profile <이름>`으로 넘긴다(생략하면 붙지 않아 기존과 동일). gitlab-mcp·dooray-mcp·kafka-mcp와 같은 `climcp.ProfileInput` 임베드 방식이고 `profile_list`가 `config profile list`를 감싼다. 프로필 지원 `grafana-cli`(v0.2.0 이상)가 필요하다. 계획: [20261017-multi-profile-extension.md](tasks/20261017-multi-profile-extension.md).

### kafka-mcp

`kafka-cli`도 내부 SDK(`go-integrations-sdk/pkg/kafka`)가 조회 전용이라 produce·토픽 생성/삭제/설정 변경·오프셋 커밋 명령이 원천적으로 없다. 다만 `grafana-mcp`와 달리 삭제류 절이 있다 — `topic_delete`는 CLI에 대응하는 명령 자체가 없어도 툴로만 등록해 항상 거부한다(`climcp.RegisterRefusedTool`, CLI를 전혀 건드리지 않는다). 토픽 삭제 요청이 실제로 들어올 개연성이 grafana의 대시보드/폴더보다 높다고 판단해서다(`docs/features/kafka-mcp.md` 참고).

| 툴 | kafka-cli 호출 | 비고 |
|---|---|---|
| `cluster_info` | `cluster info` | 읽기 |
| `topic_list` | `topic list` | 읽기 |
| `topic_view` | `topic view` | 읽기 |
| `topic_config` | `topic config` | 읽기 |
| `topic_offsets` | `topic offsets` | 읽기 |
| `group_list` | `group list` | 읽기 |
| `group_view` | `group view` | 읽기 (존재하지 않는 그룹은 에러가 아니라 `state: "Dead"`) |
| `message_peek` | `message peek` | 읽기 (컨슈머 그룹에 절대 join하지 않는다) |
| `profile_list` | `config profile list` | 읽기. 프로필 이름·bootstrap 서버·기본 여부 |
| `topic_delete` | — | **항상 거부** — CLI에 삭제 명령 자체가 없다 |

제외: `config init` — bootstrap 서버 주소를 저장하는 명령이라 사람이 로컬에서 직접 해야 한다(다른 서비스의 CLI 설정류 서브커맨드를 노출하지 않는 것과 동일 원칙).

**클러스터 여럿 — `profile` 입력(2026-10-17)**: 모든 kafka-mcp 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `kafka-cli --profile <이름>`으로 넘긴다(생략하면 붙지 않아 기존과 동일). gitlab-mcp·dooray-mcp와 같은 `climcp.ProfileInput` 임베드 방식이고 `profile_list`가 `config profile list`를 감싼다. 프로필 지원 `kafka-cli`(v0.2.0 이상)가 필요하다. 계획: [20261017-multi-profile-extension.md](tasks/20261017-multi-profile-extension.md).

### ga4-mcp

`ga4-cli`(`go-ga4-cli`)가 감싸는 내부 SDK(`go-integrations-sdk/pkg/ga4`)가 조회 전용이고 `analytics.readonly` 스코프 하나만 쓰므로 삭제·쓰기 명령이 원천적으로 없다 — 항상-거부 스텁도 두지 않는다(GA4 속성·전환 이벤트 삭제 요청이 들어올 개연성이 낮다). 인증(서비스 계정 키·ADC)은 CLI 설정이 소유하고 MCP는 자격증명을 모른다. 속성은 `property`(생략하면 CLI의 기본 속성)로 지정한다. 설계 근거: `docs/tasks/20261009-ga4-mcp.md`.

| 툴 | ga4-cli 호출 | 비고 |
|---|---|---|
| `account_summaries` | `account summaries` | 읽기 — 속성 ID 찾기 |
| `property_view` | `property view [property]` | 읽기 |
| `metadata` | `metadata [--query] [--kind]` | 읽기 (필터 없으면 이름만) |
| `report_run` | `report run` | 읽기 (`limit` 기본 100·최대 1000, `row_count`·`truncated` 반환) |
| `realtime_report` | `report realtime` | 읽기 |
| `compatibility_check` | `report compatibility` | 읽기 |
| `profile_list` | `config profile list` | 읽기. 프로필 이름·기본 여부(키 경로·속성은 없다) |

제외: `config init` — 키 경로·기본 속성을 저장하는 명령이라 사람이 로컬에서 직접 해야 한다.

**서비스 계정·속성 여럿 — `profile` 입력(2026-10-18)**: 모든 ga4-mcp 툴이 선택 입력 `profile`을 받아 `ga4-cli --profile <이름>`으로 넘긴다(생략하면 붙지 않아 기존과 동일). `property`(속성 ID)와 별개다 — `profile`은 자격증명과 기본 속성 묶음을, `property`는 그 안에서 조회할 속성을 고른다. gitlab-mcp·dooray-mcp와 같은 `climcp.ProfileInput` 임베드 방식이고 `profile_list`가 `config profile list`를 감싼다. 프로필 지원 `ga4-cli`(v0.2.0 이상)가 필요하다. 계획: [20261017-multi-profile-extension.md](tasks/20261017-multi-profile-extension.md).

### sonarqube-mcp

`sonar-cli`(`go-sonar-cli`)가 감싸는 내부 SDK(`go-integrations-sdk/pkg/sonarqube`)가 조회 전용이라 삭제·쓰기 명령이 없다 — 항상-거부 스텁도 두지 않는다. 자체 설치형(Server)과 SonarQube Cloud를 같은 툴로 지원하며, 어느 인스턴스인지는 CLI 프로필(`url`·`token`·`type`·`organization`)이 정하고 툴은 `profile` 입력으로 고른다. 인증은 CLI 설정이 소유하고 MCP는 자격증명을 모른다. 설계 근거: `docs/tasks/20261009-sonarqube-mcp.md`.

토큰 절약 기본값은 이 서버가 정한다 — `issue_list`는 새 코드 + 심각도 `HIGH,BLOCKER,CRITICAL` + 50건이 기본이고(`new_code=false`·`severity=ALL`·`limit`으로 넓힘), `coverage_files`는 새 코드 + 20개, `uncovered_lines`는 소스 본문 없이 줄 번호만 돌려준다.

| 툴 | sonar-cli 호출 | 비고 |
|---|---|---|
| `project_list` | `project list [--query] [--limit]` | 읽기 |
| `quality_gate_status` | `qualitygate status <project>` | 읽기 — 실패한 조건 |
| `issue_list` | `issue list <project>` | 읽기 (`new_code`·`severity`·`type`·`file`·`limit`) |
| `measures` | `measure get <project> [--metrics]` | 읽기 |
| `coverage_files` | `coverage files <project>` | 읽기 |
| `uncovered_lines` | `coverage lines <fileKey> [--from] [--to]` | 읽기 |
| `rule_view` | `rule view <ruleKey>` | 읽기 |

프로젝트를 다루는 툴은 `branch` 또는 `pull_request`를 받는다. 제외: `config init` — 토큰을 저장하는 명령이라 사람이 로컬에서 직접 해야 한다.

### cloudflare-mcp

`cloudflare-cli`(`go-cloudflare-cli`, SDK `go-integrations-sdk/pkg/cloudflare`는 공식 `cloudflare-go/v4` 래퍼)는 조회와 **DNS 레코드 추가 하나**만 한다. 추가는 기존 것을 바꾸거나 없애지 않고 같은 타입·이름이 있으면 `conflict`로 만들지 않으므로 "위험하지 않은 생성"으로 노출한다. 레코드 수정·삭제는 CLI에 없고, `dns_record_delete`는 항상-거부 스텁이다. 인증(API 토큰)은 CLI 프로필이 소유하고 MCP는 모른다. 모든 툴은 `profile`(CLI 프로필=계정)을 받고 생략하면 기본 프로필이다. 설계 근거: `docs/tasks/20261009-cloudflare-mcp.md`.

| 툴 | cloudflare-cli 호출 | 비고 |
|---|---|---|
| `zone_list` | `zone list [--name] [--limit]` | 읽기 |
| `zone_view` | `zone view <zone>` | 읽기 |
| `dns_record_list` | `dns list <zone> [--type] [--name] [--limit]` | 읽기 |
| `dns_record_create` | `dns create <zone> --type --name --content [--ttl] [--proxied] [--comment]` | 쓰기(추가 전용) |
| `worker_list` | `worker list` | 읽기 |
| `pages_project_list` | `pages list` | 읽기 |
| `pages_deployment_list` | `pages deployments <project> [--limit]` | 읽기 |
| `dns_record_delete` | — | 항상 거부 — Cloudflare 대시보드에서 사람이 직접 |

제외: `config init` — 토큰을 저장하는 명령이라 사람이 로컬에서 직접 해야 한다.

### aws-mcp

`aws-ro-cli`(`go-aws-cli`, SDK `go-integrations-sdk/pkg/aws`는 공식 `aws-sdk-go-v2` 래퍼)는 이름 그대로 **조회 전용**이라 쓰기 툴이 없다. AWS의 "위험하지 않은 생성·수정"은 서비스마다 갈리고 비용·보안 영향이 있어 1차에 넣지 않았다. `s3_object_delete`는 항상-거부 스텁이다. 비밀 값은 돌려주지 않는다 — SSM은 이름·타입·수정 시각만, S3는 객체 본문을 읽지 않는다. 인증은 `aws-ro-cli` 설정 파일(`~/.aws-ro-cli/config.yaml`)의 프로필 값만 쓰고(`~/.aws`·`AWS_*`·SSO 표준 체인은 읽지 않는다, 2026-10-18 — 계획 [20261017-aws-own-profiles.md](tasks/20261017-aws-own-profiles.md)) MCP는 자격증명을 모른다. 모든 툴(`profile_list`·거부 스텁 제외)은 `profile`(aws-ro-cli 프로필 이름, 생략하면 `default`)·`region`(생략하면 프로필의 리전)을 받는다. 이 서버를 AI 세션에 등록하면 해당 프로필의 조회 권한에 닿으므로 읽기 전용 IAM 프로필을 쓰는 것을 권한다. 설계 근거: `docs/tasks/20261009-aws-mcp.md`.

| 툴 | aws-ro-cli 호출 | 비고 |
|---|---|---|
| `caller_identity` | `whoami` | 읽기 — 어느 계정·역할인지 |
| `ec2_instance_list` | `ec2 list [--state] [--tag k=v] [--limit]` | 읽기 |
| `ecs_service_list` | `ecs services <cluster> [--limit]` | 읽기 |
| `ecs_task_list` | `ecs tasks <cluster> [--service] [--limit]` | 읽기 |
| `logs_tail` | `logs tail <group> [--since] [--filter] [--limit]` | 읽기 (기본 최근 15분·100줄) |
| `s3_object_list` | `s3 ls <bucket> [--prefix] [--limit]` | 읽기 (본문 없음) |
| `rds_instance_list` | `rds list [--limit]` | 읽기 |
| `ssm_parameter_list` | `ssm list [--path] [--limit]` | 읽기 (값 없음) |
| `profile_list` | `config profile list` | 읽기 — 프로필 이름·리전·기본 여부(키 없음) |
| `s3_object_delete` | — | 항상 거부 — 사람이 직접 |

### quality-mcp

`quality-cli`는 프로젝트 빌드가 이미 만든 커버리지 보고서(JaCoCo XML·Cobertura XML·lcov·Go coverprofile)를 **읽기만** 한다 — 테스트를 실행하지 않고 쓰기·삭제 명령이 없어 거부 스텁도 두지 않는다. AI의 흐름은 "셸에서 보고서 생성 → `coverage_uncovered_changes` → 그 줄을 지나는 테스트 작성 → 다시 생성·확인"이다. 바뀐 줄은 CLI가 `git diff --unified=0 $(git merge-base <base> HEAD)` 한 번으로 계산해 커밋·미커밋·추적 전 새 파일을 함께 본다. 소스 본문은 응답에 싣지 않고 파일별 줄 범위만 돌려준다. MCP 서버의 작업 디렉터리가 대상 저장소라는 보장이 없어 `path`를 필수로 받는다. 설계 근거: `docs/tasks/20261009-quality-mcp.md`.

| 툴 | quality-cli 호출 | 비고 |
|---|---|---|
| `coverage_summary` | `coverage summary --path [--report]… [--format] [--limit]` | 읽기 — 파일별 줄 커버리지, 낮은 순 |
| `coverage_uncovered_changes` | `coverage uncovered --path [--report]… [--format] [--limit] [--base]` | 읽기 — 바뀐 줄 중 실행 안 된 줄 범위 |

### youtube-mcp

`youtube-cli`는 YouTube Data API v3(채널·영상·재생목록·댓글·자막)와 Analytics API v2(통계)를 감싼다. 인증은 서비스 계정이 아니라 **OAuth 사용자 동의**다(업로드·통계가 채널 소유자 권한을 요구). 클라이언트 JSON·리프레시 토큰은 CLI가 `~/.youtube-cli/`에 두고, `auth login`은 브라우저가 필요해 MCP 툴로 노출하지 않는다 — `auth` 오류면 사람이 터미널에서 `youtube-cli auth login`을 실행한다. 쓰기 툴은 업로드·수정·재생목록·답글·자막 업로드이고 모두 추가·변경만 한다. 삭제류 5개(`video_delete`·`playlist_delete`·`playlist_item_remove`·`comment_delete`·`caption_delete`)는 항상-거부 스텁이다. 업로드·재생목록 생성의 기본 공개 상태는 `private`이며(MCP가 `--privacy private`를 명시해 넘긴다), `public`은 사용자가 명시했을 때만 쓰도록 툴 설명에 적었다. 파일은 base64가 아니라 로컬 **경로**로 받는다(MCP가 사용자 PC에서 돈다). 모든 툴은 `profile`(채널)을 받는다. 설계 근거: `docs/tasks/20261009-youtube-mcp.md`.

| 툴 | youtube-cli 호출 | 비고 |
|---|---|---|
| `channel_view` | `channel view [channelId]` | 읽기 |
| `video_list`·`video_view` | `video list [--playlist] [--limit]` · `video view <id>` | 읽기 (설명은 목록에서 200자) |
| `search` | `search <query> [--channel] [--type] [--limit]` | 읽기 (호출당 쿼터 100) |
| `video_upload` | `video upload <파일> --title … --privacy private` | 쓰기 (쿼터 약 1,600) |
| `video_update` | `video update <id> [--title] [--description] [--tags] [--privacy] [--publish-at]` | 쓰기 — `description`·`tags`는 생략=유지, 빈 값=비움 |
| `video_thumbnail_set` | `video thumbnail <id> <이미지>` | 쓰기 |
| `playlist_list`·`playlist_view` | `playlist list` · `playlist view <id>` | 읽기 |
| `playlist_create`·`playlist_update`·`playlist_item_add` | `playlist create`·`update`·`add` | 쓰기 (생성 기본 private) |
| `comment_list`·`comment_reply` | `comment list <video>` · `comment reply <id> --text` | 읽기 · 쓰기(공개 답글) |
| `caption_list`·`caption_upload` | `caption list <video>` · `caption upload <video> <파일> --language` | 읽기 · 쓰기 |
| `analytics_report` | `analytics report --metrics … [--dimensions] [--start] [--end] [--video] [--filters] [--sort] [--limit]` | 읽기 (API 지표·차원 이름 그대로) |
| 삭제류 5개 | — | 항상 거부 — YouTube Studio에서 사람이 직접 |

제외: `config init`·`auth login|status|logout` — 클라이언트 파일 경로·로그인은 사람이 로컬에서 직접 해야 한다.

### slack-mcp

`slack-cli`가 감싸는 내부 SDK(`go-integrations-sdk/pkg/slack`)는 채널·스레드·사용자 조회에 더해 메시지 송신을 제공한다 — 이 서비스는 다른 다섯과 달리 **쓰기(메시지 송신)가 존재 이유다.** `message_send`/`message_reply`/`dm_send`는 전송 후 취소할 수 없는 쓰기지만, GitLab의 `mr_merge`처럼 코드·히스토리를 되돌릴 수 없게 만드는 것이 아니라 "메시지가 이미 전달됐다"는 사회적 사실만 남기므로 별도 위험 등급 논의 없이 포함했다 — Description에 "전송 후 취소할 수 없다"만 명시한다. `message_delete`는 SDK에 대응 함수가 없어도 `kafka-mcp`의 `topic_delete`와 같은 이유로 항상-거부 스텁을 둔다. Socket Mode(이벤트 수신)는 SDK 자체에 없어 어느 툴도 노출하지 않는다.

| 툴 | slack-cli 호출 | 비고 |
|---|---|---|
| `channel_list` | `channel list` | 읽기 |
| `channel_view` | `channel view` | 읽기 |
| `channel_members` | `channel members` | 읽기 |
| `message_list` | `message list` | 읽기 |
| `message_send` | `message send` | 쓰기 (전송 후 취소 불가) |
| `message_reply` | `message reply` | 쓰기 (전송 후 취소 불가) |
| `message_update` | `message update` | 쓰기 (되돌릴 수 있음 — 다시 update) |
| `thread_view` | `thread view` | 읽기 (첫 원소는 스레드의 부모 메시지) |
| `user_list` | `user list` | 읽기 |
| `user_view` | `user view` | 읽기 |
| `dm_send` | `dm send` | 쓰기 (전송 후 취소 불가) |
| `profile_list` | `config profile list` | 읽기. 프로필 이름·기본 여부(봇 토큰 없음) |
| `message_delete` | — | **항상 거부** — SDK에 삭제 함수 자체가 없다 |

제외: `config init` — 봇 토큰을 저장하는 명령이라 사람이 로컬에서 직접 해야 한다(다른 서비스의 CLI 설정류 서브커맨드를 노출하지 않는 것과 동일 원칙).

**워크스페이스 여럿 — `profile` 입력(2026-10-18)**: 모든 slack-mcp 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `slack-cli --profile <이름>`으로 넘긴다(생략하면 붙지 않아 기존과 동일). gitlab-mcp·dooray-mcp·grafana-mcp·kafka-mcp·ga4-mcp와 같은 `climcp.ProfileInput` 임베드 방식이고 `profile_list`가 `config profile list`를 감싼다. 프로필 지원 `slack-cli`(v0.2.0 이상)가 필요하다. 계획: [20261017-multi-profile-extension.md](tasks/20261017-multi-profile-extension.md).

### MCP 실행 파일 배포 (GitHub Release)

`.github/workflows/ci.yml`의 `release` job이 `v*` 태그에서 stdio MCP 13개(gitlab·dooray·git·github·grafana·kafka·slack·ga4·cloudflare·aws·quality·sonarqube·youtube)를 darwin arm64/amd64로 빌드해 한 Release에 `<서비스>-darwin-<arch>` 자산으로 올린다. 저장소 태그 하나가 전 서비스의 버전이다. webhook·poll형 상시 daemon은 대상이 아니다. 하이브 같은 소비자는 이 자산과, 그 MCP가 감싸는 CLI 저장소의 `<cli>-darwin-<arch>` 자산을 최신 Release에서 받아 `~/.local/bin`에 실행 권한과 함께 설치한다.

### CLI 바이너리 배포 (GitLab Package Registry)

> **현황(2026-10-01)**: CLI 저장소는 GitHub `hive-ao`로 이관됐고 태그 push 시 GitHub Release로 바이너리를 발행한다. 아래는 GitLab Package Registry 시절의 설계이며, 이 저장소 `build.sh`의 다운로드 경로를 GitHub Release 기준으로 옮기는 작업은 아직 남아 있다.

각 MCP 서비스를 쓰려면 대응하는 CLI 바이너리가 필요한데, 지금까지는 원본 CLI 저장소를 직접 체크아웃해 빌드해야 했다. 저장소가 아직 비공개라 Homebrew tap 같은 공개 배포 경로는 못 쓴다(2026-07-13 `github-cli`로 먼저 검토·적용, `docs/idea-` 문서 없이 대화로 결정 후 바로 채택 — 아래 대안 비교 참고). 같은 날 나머지 세 CLI(`gitlab-cli`/`dooray-cli`/`git-cli`)에도 동일 패턴을 확장했다.

검토한 대안:

| 방식 | 내용 | 채택 여부 |
|---|---|---|
| `go:embed`로 각 MCP 바이너리에 대응 CLI를 내장 | `go-devopsman`이 React 정적 자산을 embed하는 것과 같은 패턴 | 기각 — 두 프로젝트의 빌드 순서·버전이 다시 얽혀, `mcp-design.md`가 이미 기각한 "CLI 로직 이식"(위 "핵심 결정" 표의 안 B)과 같은 종류의 결합도 문제가 재발함 |
| `build.sh`가 CLI 소스를 직접 clone/build | 로컬에 두 소스 다 있어야 함 | 기각 — "소스코드를 다 갖고 있어야 하는" 문제가 그대로 남음 |
| **GitLab Package Registry(Generic package)에서 컴파일된 바이너리만 다운로드** | 각 CLI가 태그 push 시 바이너리를 올리고, 대응 MCP 서비스의 `build.sh`가 그 바이너리만 받음 | **채택** |

- 각 CLI 저장소의 `.gitlab-ci.yml`에 `publish` 스테이지 추가 — `$CI_COMMIT_TAG`가 있을 때만 동작, darwin arm64/amd64를 빌드해 `CI_JOB_TOKEN`으로 프로젝트의 Generic package에 업로드. main push마다는 올리지 않는다.
- 각 MCP 서비스의 `build.sh`는 버전 고정 파일(npm `package.json`의 의존성 버전 고정과 같은 역할)에 명시된 버전을 `GITLAB_PACKAGE_TOKEN` 환경변수(GitLab PAT, scope: `read_api`)로 인증해 GitLab Package Registry API에서 받아 설치한다. 토큰이 없으면 다운로드를 건너뛰고 안내만 출력 — 기존 로컬 빌드 방식(CLI 저장소를 직접 체크아웃해 `build.sh` 실행)은 그대로 유효하다.
- `GITLAB_PACKAGE_TOKEN`은 매번 shell에 `export`하는 대신 저장소 루트의 `.env`(`.env.example` 참고, 커밋 안 함)로도 줄 수 있다(2026-07-14) — `config.yaml`은 각 CLI(`gitlab-cli` 등) 런타임 설정이라 빌드 스크립트가 참조하기엔 성격이 안 맞다는 사용자 판단으로, 4개 서비스의 `build.sh`가 자신의 위치 기준 `../../.env`를 `GITLAB_PACKAGE_TOKEN`이 비어있을 때만 로드하도록 했다(shell에 이미 export된 값이 우선).
- GitLab 호스트(`GITLAB_API_URL`, 기본 `https://gitlab.frefins.link/api/v4`)와 프로젝트 경로(서비스별 `<CLI>_GITLAB_PROJECT` — `GITHUB_CLI_GITLAB_PROJECT`/`GIT_CLI_GITLAB_PROJECT`/`GITLAB_CLI_GITLAB_PROJECT`/`DOORAY_CLI_GITLAB_PROJECT`)도 환경변수로 오버라이드 가능하다(2026-07-14, 사용자가 "패키지 저장소 위치도 하드코딩하지 말고 환경변수로" 요청). 기본값은 각 `build.sh`에 이 프로젝트 기준으로 내장되어 있어 평소엔 비워둬도 된다 — 다른 GitLab 인스턴스나 fork된 프로젝트를 쓸 때만 채운다. CLI 이름 자체(`github-cli` 등)나 `APP_NAME`, 빌드 대상 OS(`darwin`)는 이 스크립트의 정체성을 정의하는 상수라 오버라이드 대상에서 제외했다.
- CLI가 이미 설치되어 있으면 버전 확인 없이 건너뛴다 — dooray-cli의 "PATH 우선순위 주의"(아래 참고)와 마찬가지로, 새 버전을 받으려면 기존 바이너리를 지우거나 버전 고정 파일을 올린 뒤 재실행해야 한다.

| MCP 서비스 | CLI | GitLab 프로젝트 경로 | 버전 고정 파일 |
|---|---|---|---|
| `github-mcp` | `github-cli` | `sk.choi/go-github-cli` | `GITHUB_CLI_VERSION` |
| `git-mcp` | `git-cli` | `sk.choi/go-git-cli` | `GIT_CLI_VERSION` |
| `gitlab-mcp` | `gitlab-cli` | `frefins/go-gitlab-cli` | `GITLAB_CLI_VERSION` |
| `dooray-mcp` | `dooray-cli` | `frefins/go-dooray-cli` | `DOORAY_CLI_VERSION` |

`grafana-mcp`는 이 표에 없다 — `go-grafana-cli`에 publish CI(`.gitlab-ci.yml`)는 이미 있지만 아직 발행된 git tag가 없어 받아올 버전이 없다(2026-07-19). `grafana-mcp/build.sh`는 PATH 탐색 + `GRAFANA_MCP_CLI_BIN` 오버라이드만 지원한다. 태그가 생기면 이 표에 추가하고 `build.sh`에 동일한 다운로드 옵션을 넣는 후속 작업으로 넘긴다.

## 바이너리 경로 해석

`pkg/climcp.ResolveBinary(name, envVar)`:

1. `envVar`(예: `GITLAB_MCP_CLI_BIN`, `DOORAY_MCP_CLI_BIN`, `GIT_MCP_CLI_BIN`, `GITHUB_MCP_CLI_BIN`, `GRAFANA_MCP_CLI_BIN`)가 설정되어 있으면 그 경로를 그대로 사용.
2. 아니면 `exec.LookPath(name)`으로 PATH에서 탐색.
3. 둘 다 실패하면 서버 시작을 중단하고 "`gitlab-cli`가 설치되어 있지 않습니다. go-gitlab-cli를 먼저 빌드/설치하세요" 형태의 안내 에러로 종료.

바이너리 자동 설치(`go install` 등)는 이번 범위에 포함하지 않는다 — 아래 "현재 구현 한계" 참고.

**PATH 우선순위 주의:** `go-dooray-cli`의 `build.sh`는 `/usr/local/bin`에, `go-gitlab-cli`의 `build.sh`는 `~/.local/bin`에 설치한다. macOS 기본 `PATH`에서는 `/usr/local/bin`이 `~/.local/bin`보다 먼저 온다. 즉 `dooray-cli`를 재빌드하지 않고 오래 방치하면, `exec.LookPath`가 항상 그 오래된 `/usr/local/bin/dooray-cli`를 먼저 찾는다 — `dooray-mcp`가 최신 명령(`post list`, `--agent` 등)을 호출해도 구버전 바이너리엔 그 서브커맨드 자체가 없어 실패한다. `dooray-cli`를 최신으로 유지하려면 `go-dooray-cli`에서 주기적으로 `./build.sh`를 다시 실행해야 한다.

## mcp.json 연결

```json
{
  "mcpServers": {
    "gitlab": { "command": "gitlab-mcp" },
    "dooray": { "command": "dooray-mcp" },
    "git": { "command": "git-mcp" },
    "github": { "command": "github-mcp" },
    "grafana": { "command": "grafana-mcp" }
  }
}
```

`gitlab-mcp`/`dooray-mcp`/`git-mcp`/`github-mcp`/`grafana-mcp` 바이너리를 PATH에 설치하면 `command`에 이름만 쓰면 된다. PATH에 없으면 절대경로를 `command`에 지정한다.

## 현재 구현 한계

- `go install` 기반 바이너리 자동 설치(brew/npm의 Go 버전)는 여전히 미구현이고 시도할 계획도 없다. `go-gitlab-cli`의 `go.mod` module 경로가 현재 `go-gitlab-cli`로만 되어 있어 실제 호스팅 주소(`gitlab.frefins.link/frefins/go-gitlab-cli`)와 다르고, `go-dooray-cli`도 module이 `github.com/syaku/go-dooray-cli`로 선언돼 있지만 실제로는 같은 사설 GitLab에 있어 `go install`이 어디서 받아올지 알 수 없는 상태다 — 대신 아래 "CLI 바이너리 배포" 절의 GitLab Package Registry 다운로드 방식(4개 CLI 모두 적용, `go install`이 아니라 컴파일된 바이너리를 사설 레지스트리에서 받는 방식이라 module 경로 문제와 무관)으로 대체했다. PATH에도 없고 `GITLAB_PACKAGE_TOKEN`도 없으면 안내 에러로 종료한다.
- CI/CD, Docker 배포(`deployments/docker-compose.yml`)는 아직 구성하지 않았다. stdio 기반 MCP 서버는 Docker 배포와 성격이 맞지 않아 필요성이 생기면 그때 재검토한다.
- `mr_close`/`pr_merge`는 항상 `--yes`를 붙여 확인 프롬프트를 건너뛴다 (`--agent` 모드가 이미 프롬프트를 생략하므로 중복 안전장치).
- `git-mcp`는 `git-cli`가 `--agent --json` 모드를 지원하는 버전(`go-git-cli`의 `docs/work-20260713-2.md` 이후)이어야 동작한다. 오래된 `git-cli`가 PATH에 남아 있으면 `git-cli`가 `--agent`/`--json` 플래그를 알 수 없는 pass-through 인자로 그대로 git에 넘겨 실패한다 — dooray-cli의 "PATH 우선순위 주의"와 같은 종류의 문제이므로, `git-cli`를 최신으로 유지하려면 `go-git-cli`에서 `./build.sh`를 다시 실행해야 한다.
- `github-mcp`의 `pr_review_create`는 `go-github-cli`의 `--comment path:line:body` 반복 플래그를 그대로 흘려보낸다 — `comments[].body`에 `\n`이 있으면 공백으로 치환해 한 줄로 만든다(`path:line:body` 파싱이 콜론 기준이라 개행이 있으면 안전하지 않기 때문). 여러 줄 인라인 댓글이 필요해지면 별도로 재검토한다.
