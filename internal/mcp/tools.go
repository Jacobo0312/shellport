package mcp

// ToolDefs returns the list of tools exposed by the MCP server.
func ToolDefs() []ToolDef {
	return []ToolDef{
		{
			Name: "terminal_get_session",
			Description: "Call this FIRST when the user mentions their session, server, remote machine, or any remote work. " +
				"Answers: is there an active SSH session? Which server is the user connected to? How long have they been connected? " +
				"What directory are they currently in? What was the last command they ran? " +
				"Returns connection status (active/inactive), host, user, port, uptime, current directory, last command, and output/history buffer stats. " +
				"If no session is active, this tool will report an error — do not try to read session.json directly.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name: "terminal_get_output",
			Description: "Returns the raw terminal screen content from the active SSH session — exactly what the user currently sees on their remote terminal. " +
				"This captures everything: commands the user ran, output of those commands, file contents they viewed (e.g. via cat or less), " +
				"error messages, directory listings, git status output, and more. " +
				"Use this to understand the user's remote working context or to answer questions about what they saw, ran, or encountered remotely. " +
				"Always call terminal_get_session first to confirm a session is active. " +
				"Use a higher 'lines' value (150–300) when the user asks about file contents, logs, or lengthy command output. " +
				"Do NOT read session.json directly — use this tool instead.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"lines": map[string]any{
						"type": "integer",
						"description": "Number of recent terminal lines to retrieve. " +
							"Use 50 (default) for a quick glance, 150–300 when the user asks about file contents, logs, or lengthy output. Max 300.",
					},
				},
			},
		},
		{
			Name: "terminal_get_history",
			Description: "Returns the structured command history with timestamps from the active SSH session — commands the user actually typed, in order. " +
				"Use for questions like 'what was my last command?', 'what have I run?', or 'show my history'. " +
				"If history is empty (the watcher may not have captured structured commands yet), " +
				"fall back to terminal_get_output to infer commands from the raw terminal output. " +
				"Always call terminal_get_session first to confirm a session is active.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"description": "Number of most-recent commands to return (default 20, max 100).",
					},
				},
			},
		},
		{
			Name: "hosts_list",
			Description: "Primary tool to query the SSH host inventory. " +
				"Use whenever the user asks about their servers, saved hosts, connections, or wants to know which hosts are available. " +
				"Returns all saved hosts with ID, label, user, host address, port, tags, and notes. " +
				"Use the optional 'tag' filter to narrow results by environment (e.g. 'prod', 'staging'). " +
				"The 'id' field returned here is what you pass to hosts_get for full details. " +
				"Do NOT run shellport CLI commands — use this tool instead.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tag": map[string]any{
						"type":        "string",
						"description": "Filter hosts by this tag (case-insensitive). Omit to list all hosts.",
					},
				},
			},
		},
		{
			Name: "hosts_get",
			Description: "Returns complete details for a specific SSH host by its ID including identity file path, tags, notes, creation date, " +
				"and a ready-to-use ssh-watch connect command. " +
				"Use when the user asks for full details about a host or wants the exact command to connect. " +
				"First call hosts_list to find the host ID, then call this tool with that ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "The host ID to look up. Obtain this from hosts_list.",
					},
				},
				"required": []string{"id"},
			},
		},
	}
}
