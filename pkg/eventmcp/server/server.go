// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package server wires the tool set shared by every event-collecting MCP
// service (list_events, get_status, wait_for_event) against a store.Store
// and notify.Notifier, and serves it over the MCP Streamable HTTP transport
// so the process can run as a persistent daemon rather than being spawned
// per client session.
package server

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

const (
	defaultListLimit   = 50
	defaultWaitLimit   = 100
	defaultWaitTimeout = 30 * time.Second
	maxWaitTimeout     = 5 * time.Minute
)

// ListEventsInput is the input for the list_events tool.
type ListEventsInput struct {
	Since int64 `json:"since,omitempty" jsonschema:"이 이벤트 ID 이후만 조회 (기본 0, 전체)"`
	Limit int   `json:"limit,omitempty" jsonschema:"최대 반환 개수 (기본 50)"`
}

// ListEventsOutput is the output for the list_events tool.
type ListEventsOutput struct {
	Events []store.Event `json:"events"`
}

// GetStatusOutput is the output for the get_status tool.
type GetStatusOutput struct {
	LastEventID   int64      `json:"last_event_id"`
	LastEventTime *time.Time `json:"last_event_time,omitempty"`
}

// WaitForEventInput is the input for the wait_for_event tool.
type WaitForEventInput struct {
	SinceID        int64 `json:"since_id,omitempty" jsonschema:"이 이벤트 ID 이후의 새 이벤트를 기다림 (기본 0, 지금부터)"`
	TimeoutSeconds int   `json:"timeout_seconds,omitempty" jsonschema:"최대 대기 시간(초), 기본 30초, 최대 300초"`
}

// WaitForEventOutput is the output for the wait_for_event tool.
type WaitForEventOutput struct {
	Events   []store.Event `json:"events"`
	TimedOut bool          `json:"timed_out"`
}

// New wires the shared tools against st and n and returns an MCP server
// named name/version. Callers serve it over a transport of their choice
// (typically mcp.NewStreamableHTTPHandler for a persistent daemon).
func New(name, version string, st store.Store, n *notify.Notifier) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: name, Version: version}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_events",
		Description: "저장된 이벤트를 ID 순으로 조회합니다 (pull 방식)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListEventsInput) (*mcp.CallToolResult, ListEventsOutput, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = defaultListLimit
		}
		events, err := st.List(ctx, in.Since, limit)
		if err != nil {
			return nil, ListEventsOutput{}, err
		}
		return nil, ListEventsOutput{Events: events}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_status",
		Description: "마지막으로 수신·저장된 이벤트의 ID와 시각을 반환합니다",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, GetStatusOutput, error) {
		events, err := st.List(ctx, 0, 1<<30)
		if err != nil {
			return nil, GetStatusOutput{}, err
		}
		if len(events) == 0 {
			return nil, GetStatusOutput{}, nil
		}
		last := events[len(events)-1]
		return nil, GetStatusOutput{LastEventID: last.ID, LastEventTime: &last.ReceivedAt}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "wait_for_event",
		Description: "since_id 이후의 새 이벤트가 도착할 때까지(또는 timeout_seconds까지) 블로킹 대기합니다",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in WaitForEventInput) (*mcp.CallToolResult, WaitForEventOutput, error) {
		if events, err := st.List(ctx, in.SinceID, defaultWaitLimit); err != nil {
			return nil, WaitForEventOutput{}, err
		} else if len(events) > 0 {
			return nil, WaitForEventOutput{Events: events}, nil
		}

		timeout := defaultWaitTimeout
		if in.TimeoutSeconds > 0 {
			timeout = min(time.Duration(in.TimeoutSeconds)*time.Second, maxWaitTimeout)
		}

		ch, cancel := n.Subscribe()
		defer cancel()

		select {
		case <-ch:
			events, err := st.List(ctx, in.SinceID, defaultWaitLimit)
			if err != nil {
				return nil, WaitForEventOutput{}, err
			}
			return nil, WaitForEventOutput{Events: events}, nil
		case <-time.After(timeout):
			return nil, WaitForEventOutput{TimedOut: true}, nil
		case <-ctx.Done():
			return nil, WaitForEventOutput{}, ctx.Err()
		}
	})

	return s
}
