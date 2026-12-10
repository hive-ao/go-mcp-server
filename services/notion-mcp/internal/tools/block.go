// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// BlockIDInput is the input of the tools that take one block ID: block_get,
// block_archive and block_restore.
type BlockIDInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"block ID"`
}

// BlockChildrenInput is the input for the block_children tool.
type BlockChildrenInput struct {
	climcp.ProfileInput
	Paging
	ID string `json:"id" jsonschema:"block ID, or a page ID to read the page body"`
}

// BlockAppendInput is the input for the block_append tool. Exactly one of text
// and children is given.
type BlockAppendInput struct {
	climcp.ProfileInput
	ID       string   `json:"id" jsonschema:"block ID, or a page ID to append to the page body"`
	Text     []string `json:"text,omitempty" jsonschema:"paragraphs to append, one paragraph block per entry"`
	Children string   `json:"children,omitempty" jsonschema:"blocks to append as a JSON array of Notion block objects (headings, lists, to-dos, code ...)"`
	After    string   `json:"after,omitempty" jsonschema:"insert after this block ID (default: at the end)"`
}

// BlockUpdateInput is the input for the block_update tool. Exactly one of
// content and text is given.
type BlockUpdateInput struct {
	climcp.ProfileInput
	ID      string `json:"id" jsonschema:"block ID"`
	Content string `json:"content,omitempty" jsonschema:"new content as a JSON object keyed by the block type (for example {\"paragraph\":{\"rich_text\":[...]}})"`
	Text    string `json:"text,omitempty" jsonschema:"replace the block's rich text with this one text (needs type)"`
	Type    string `json:"type,omitempty" jsonschema:"block type that text goes into (paragraph, heading_1, to_do ...); it must be the block's current type"`
}

// refuseArchiveInUpdate refuses a block_update that would archive the block.
// The Notion API archives a block through the top-level archived (or in_trash)
// field of the same PATCH that edits its content, so content or type naming one
// of them would get around the allow list that closes block_archive.
//
// The keys are compared without case and without surrounding blanks, and a
// content that cannot be read as a JSON object is refused instead of let
// through: a reader further down the chain (a struct decoder is case-blind)
// must not be able to see an archive field that this check did not.
func refuseArchiveInUpdate(content, typ string) error {
	if isArchiveKey(typ) {
		return fmt.Errorf("type %q는 쓸 수 없습니다: 블록 보관은 block_archive로만 하며 허용 목록이 열려 있어야 합니다", typ)
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(content), &m); err != nil {
		return fmt.Errorf("content를 JSON 객체로 읽지 못해 보관 여부를 확인할 수 없습니다: %w", err)
	}
	for key := range m {
		if isArchiveKey(key) {
			return fmt.Errorf("content의 %q는 쓸 수 없습니다: 블록 보관은 block_archive로만 하며 허용 목록이 열려 있어야 합니다", key)
		}
	}
	return nil
}

// isArchiveKey reports whether a top-level key of a block PATCH body is one of
// the fields that move a block to the trash.
func isArchiveKey(key string) bool {
	k := strings.TrimSpace(key)
	return strings.EqualFold(k, "archived") || strings.EqualFold(k, "in_trash")
}

func registerBlock(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "block_get",
		Description: "Read one Notion block." + sharedNote,
	}, bin, func(in BlockIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"block", "get"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "block_children",
		Description: "Read the child blocks of a block or page — the body of a page. Only one level is returned; call again with a child's ID for nested blocks (has_children)." + sharedNote,
	}, bin, func(in BlockChildrenInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		in.Paging.apply(&f)
		return call{args: append([]string{"block", "children"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "block_append",
		Description: "Append blocks to a block or page: text adds plain paragraphs, children adds any blocks as Notion block JSON. Give one of the two.",
	}, bin, func(in BlockAppendInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.each("text", in.Text)
		if err := f.jsonFlag("children", in.Children, '['); err != nil {
			return call{}, err
		}
		f.str("after", in.After)
		return call{args: append([]string{"block", "append"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "block_update",
		Description: "Change the content of a Notion block: content takes the Notion block JSON, text replaces the rich text (with the block's current type). Give one of the two. To move a block to the trash use block_archive — archived or in_trash inside content is refused.",
	}, bin, func(in BlockUpdateInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		if err := f.jsonFlag("content", in.Content, '{'); err != nil {
			return call{}, err
		}
		if err := refuseArchiveInUpdate(in.Content, in.Type); err != nil {
			return call{}, err
		}
		f.str("text", in.Text)
		f.str("type", in.Type)
		return call{args: append([]string{"block", "update"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "block_archive",
		Description: "Archive a Notion block (move it to the trash; block_restore brings it back)." + closedNote,
	}, bin, func(in BlockIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"block", "archive"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "block_restore",
		Description: "Restore an archived Notion block from the trash.",
	}, bin, func(in BlockIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"block", "restore"}, positional: []string{id}}, err
	})
}
