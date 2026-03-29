package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Jacobo0312/shellport/internal/model"
	"github.com/Jacobo0312/shellport/internal/store"
)

// shellQuote wraps a string in single quotes for safe shell display.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// NowFunc allows tests to inject a deterministic clock.
var NowFunc = time.Now

// ErrResult builds a ToolResult that represents an error.
func ErrResult(msg string) ToolResult {
	return ToolResult{
		IsError: true,
		Content: []ContentBlock{{Type: "text", Text: msg}},
	}
}

func HandleTerminalGetSession() ToolResult {
	s, err := store.ReadSession()
	if err != nil {
		return ErrResult(err.Error())
	}
	if !s.Active {
		return ErrResult("No active session (start shellport first)")
	}

	uptime := NowFunc().Sub(s.ConnectedAt).Round(time.Second)
	text := fmt.Sprintf(`## Active SSH Session

- **Host:** %s
- **User:** %s
- **Port:** %s
- **Connected:** %s (%s ago)
- **Current directory:** %s
- **Last command:** %s
- **Output buffer:** %d lines
- **Command history:** %d entries
- **SSH command:** `+"`%s`",
		s.Host, s.User, s.Port,
		s.ConnectedAt.Format("2006-01-02 15:04:05"),
		uptime,
		s.CurrentDir, s.LastCommand,
		len(s.OutputLines), len(s.CommandHistory),
		s.SSHCommand,
	)
	return ToolResult{Content: []ContentBlock{{Type: "text", Text: text}}}
}

func HandleTerminalGetOutput(args json.RawMessage) ToolResult {
	s, err := store.ReadSession()
	if err != nil {
		return ErrResult(err.Error())
	}
	if !s.Active {
		return ErrResult("No active session (start shellport first)")
	}

	lines := 50
	if args != nil {
		var p struct {
			Lines int `json:"lines"`
		}
		if err := json.Unmarshal(args, &p); err == nil && p.Lines > 0 {
			lines = p.Lines
		}
	}
	if lines > 300 {
		lines = 300
	}

	output := s.OutputLines
	if len(output) > lines {
		output = output[len(output)-lines:]
	}

	text := "```\n" + strings.Join(output, "\n") + "\n```"
	return ToolResult{Content: []ContentBlock{{Type: "text", Text: text}}}
}

func HandleTerminalGetHistory(args json.RawMessage) ToolResult {
	s, err := store.ReadSession()
	if err != nil {
		return ErrResult(err.Error())
	}
	if !s.Active {
		return ErrResult("No active session (start shellport first)")
	}

	limit := 20
	if args != nil {
		var p struct {
			Limit int `json:"limit"`
		}
		if err := json.Unmarshal(args, &p); err == nil && p.Limit > 0 {
			limit = p.Limit
		}
	}
	if limit > 100 {
		limit = 100
	}

	history := s.CommandHistory
	if len(history) > limit {
		history = history[len(history)-limit:]
	}

	var lines []string
	for i, cmd := range history {
		lines = append(lines, fmt.Sprintf("%d. `%s` — %s", i+1, cmd.Cmd, cmd.At.Format("15:04:05")))
	}

	if len(lines) == 0 {
		return ToolResult{Content: []ContentBlock{{Type: "text", Text: "No commands recorded yet."}}}
	}
	return ToolResult{Content: []ContentBlock{{Type: "text", Text: strings.Join(lines, "\n")}}}
}

func HandleHostsList(args json.RawMessage) ToolResult {
	hosts, err := store.LoadHosts()
	if err != nil {
		return ErrResult(err.Error())
	}

	var tagFilter string
	if args != nil {
		var p struct {
			Tag string `json:"tag"`
		}
		if err := json.Unmarshal(args, &p); err == nil {
			tagFilter = p.Tag
		}
	}

	var lines []string
	for _, h := range hosts {
		if tagFilter != "" {
			found := false
			for _, t := range h.Tags {
				if strings.EqualFold(t, tagFilter) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		tagsStr := ""
		if len(h.Tags) > 0 {
			tagsStr = " | " + strings.Join(h.Tags, ", ")
		}
		noteStr := ""
		if h.Note != "" {
			noteStr = " | " + h.Note
		}
		lines = append(lines, fmt.Sprintf("- **%s** (%s) → %s@%s:%s%s%s",
			h.Label, h.ID, h.User, h.Host, h.Port, tagsStr, noteStr))
	}

	if len(lines) == 0 {
		return ToolResult{Content: []ContentBlock{{Type: "text", Text: "No hosts found."}}}
	}
	return ToolResult{Content: []ContentBlock{{Type: "text", Text: strings.Join(lines, "\n")}}}
}

func HandleHostsGet(args json.RawMessage) ToolResult {
	if args == nil {
		return ErrResult("Missing required parameter: id")
	}
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(args, &p); err != nil || p.ID == "" {
		return ErrResult("Missing required parameter: id")
	}

	hosts, err := store.LoadHosts()
	if err != nil {
		return ErrResult(err.Error())
	}

	for _, h := range hosts {
		if h.ID == p.ID {
			// Validate before building the display command
			if err := model.ValidateHost(h); err != nil {
				return ErrResult(fmt.Sprintf("Host entry has invalid data: %v", err))
			}

			connectCmd := "ssh-watch"
			if h.IdentityFile != "" {
				connectCmd += " -i " + shellQuote(h.IdentityFile)
			}
			if h.Port != "" && h.Port != "22" {
				connectCmd += " -p " + h.Port
			}
			connectCmd += fmt.Sprintf(" %s@%s", h.User, h.Host)

			text := fmt.Sprintf(`## %s

| Field | Value |
|-------|-------|
| ID | %s |
| Host | %s |
| User | %s |
| Port | %s |
| Identity | %s |
| Tags | %s |
| Note | %s |
| Created | %s |

**Connect:** `+"`%s`",
				h.Label, h.ID, h.Host, h.User, h.Port,
				h.IdentityFile, strings.Join(h.Tags, ", "), h.Note,
				h.CreatedAt, connectCmd,
			)
			return ToolResult{Content: []ContentBlock{{Type: "text", Text: text}}}
		}
	}
	return ErrResult(fmt.Sprintf("Host '%s' not found", p.ID))
}
