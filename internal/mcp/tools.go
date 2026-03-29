package mcp

// ToolDefs returns the list of tools exposed by the MCP server.
func ToolDefs() []ToolDef {
	return []ToolDef{
		{
			Name:        "terminal_get_session",
			Description: "Returns the full state of the active SSH session including host, user, port, uptime, current directory, last command, and buffer stats.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "terminal_get_output",
			Description: "Returns the last N lines of terminal output from the active SSH session.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"lines": map[string]any{
						"type":        "integer",
						"description": "Number of lines to return (default 50, max 300)",
					},
				},
			},
		},
		{
			Name:        "terminal_get_history",
			Description: "Returns command history with timestamps from the active SSH session.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"description": "Number of commands to return (default 20, max 100)",
					},
				},
			},
		},
		{
			Name:        "hosts_list",
			Description: "Lists all saved SSH hosts from the inventory.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tag": map[string]any{
						"type":        "string",
						"description": "Optional tag to filter hosts by",
					},
				},
			},
		},
		{
			Name:        "hosts_get",
			Description: "Returns full details for one SSH host by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "Host ID to look up",
					},
				},
				"required": []string{"id"},
			},
		},
	}
}
