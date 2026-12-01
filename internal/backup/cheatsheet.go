// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

package backup

import (
	"context"
	"fmt"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// pick prefers lang, falling back to the other language.
func pick(t model.LangText, lang string) string {
	a, b := t.UZ, t.EN
	if lang == "en" {
		a, b = b, a
	}
	if a != "" {
		return a
	}
	return b
}

func pickBody(e model.Explanation, lang string) *model.ExplanationBody {
	a, b := e.UZ, e.EN
	if lang == "en" {
		a, b = b, a
	}
	if a != nil {
		return a
	}
	return b
}

// mdCell makes text safe inside a Markdown table cell.
func mdCell(s string) string {
	return strings.NewReplacer("|", `\|`, "\r", " ", "\n", " ").Replace(s)
}

// Cheatsheet renders a Markdown cheat-sheet for one tool, optionally scoped
// to one category, in one language (SPEC §14). Placeholders are NEVER
// filled: each command's raw template text is used exactly as stored, so
// no target value can leak into a file meant to be shared.
func Cheatsheet(ctx context.Context, s *store.Store, toolSlug, category, lang string) ([]byte, error) {
	tool, err := s.GetTool(ctx, toolSlug)
	if err != nil {
		return nil, err
	}
	cats, err := s.ListCategories(ctx, toolSlug)
	if err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	cmds, _, err := s.ListCommands(ctx, toolSlug, store.CommandFilter{Category: category}, 10000, 0)
	if err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "# %s\n", tool.Name)
	for _, c := range cats { // already ordered by ord, slug
		if category != "" && c.Slug != category {
			continue
		}
		var in []store.CommandDetail
		for _, cmd := range cmds {
			if cmd.Category == c.Slug {
				in = append(in, cmd)
			}
		}
		if len(in) == 0 {
			continue
		}
		name := pick(c.Name, lang)
		if name == "" {
			name = c.Slug
		}
		fmt.Fprintf(&sb, "\n## %s\n", name)
		for _, cmd := range in {
			title := pick(cmd.Title, lang)
			if title == "" {
				title = cmd.Command.Command
			}
			fmt.Fprintf(&sb, "\n### %s\n\n```\n%s\n```\n", strings.ReplaceAll(title, "\n", " "), cmd.Command.Command)
			body := pickBody(cmd.Explanation, lang)
			if body == nil {
				continue
			}
			if body.Summary != "" {
				fmt.Fprintf(&sb, "\n%s\n", body.Summary)
			}
			if len(body.Flags) > 0 {
				sb.WriteString("\n| Flag | Description |\n|---|---|\n")
				for _, f := range body.Flags {
					fmt.Fprintf(&sb, "| `%s` | %s |\n", strings.ReplaceAll(mdCell(f.Flag), "`", "'"), mdCell(f.Desc))
				}
			}
		}
	}
	return []byte(sb.String()), nil
}
