package mcp

import "fmt"

// PromptDefs returns the list of MCP prompts exposed by the server.
func PromptDefs() []PromptDef {
	return []PromptDef{
		{
			Name: "session-overview",
			Description: "Get a complete picture of the user's active SSH session: " +
				"which server they're connected to, how long they've been on, what they were doing, " +
				"and what's currently visible on their terminal screen.",
			Arguments: []PromptArgument{},
		},
		{
			Name: "remote-help",
			Description: "Help the user with a specific task on their remote server. " +
				"Always reads the active SSH session for context before answering — " +
				"use this instead of guessing or reading raw files.",
			Arguments: []PromptArgument{
				{
					Name:        "task",
					Description: "The task or question the user needs help with on their remote server.",
					Required:    true,
				},
			},
		},
		{
			Name: "host-lookup",
			Description: "Look up saved SSH hosts from the shellport inventory and show full connection details. " +
				"Use when the user asks about a specific server or wants to connect.",
			Arguments: []PromptArgument{
				{
					Name:        "host_name",
					Description: "Name, label, or partial ID of the host to look up. Omit to list all hosts.",
					Required:    false,
				},
			},
		},
	}
}

// HandleGetPrompt returns the prompt messages for a given prompt name and arguments.
func HandleGetPrompt(name string, args map[string]string) (GetPromptResult, error) {
	switch name {
	case "session-overview":
		return GetPromptResult{
			Description: "Overview of the active SSH session",
			Messages: []PromptMessage{
				{
					Role: "user",
					Content: ContentBlock{
						Type: "text",
						Text: "Use the shellport MCP tools to give me a complete overview of my current SSH session.\n\n" +
							"Follow these steps in order:\n" +
							"1. Call `terminal_get_session` — get connection info (host, user, port, uptime, current directory, last command)\n" +
							"2. Call `terminal_get_output` with lines=100 — see what's currently visible on my terminal screen\n" +
							"3. Call `terminal_get_history` — see what commands I've run this session\n" +
							"4. Summarize everything: which server I'm on, how long I've been connected, what I was doing, and what's on screen now.\n\n" +
							"Do NOT read session.json or hosts.json directly — use the MCP tools only.",
					},
				},
			},
		}, nil

	case "remote-help":
		task := args["task"]
		if task == "" {
			return GetPromptResult{}, fmt.Errorf("missing required argument: task")
		}
		return GetPromptResult{
			Description: "Help with a remote server task",
			Messages: []PromptMessage{
				{
					Role: "user",
					Content: ContentBlock{
						Type: "text",
						Text: fmt.Sprintf(
							"I need help with the following on my remote server: %s\n\n"+
								"Before answering, do this in order:\n"+
								"1. Call `terminal_get_session` — confirm there is an active session and identify WHICH server I'm on\n"+
								"2. Call `terminal_get_output` with lines=150 — read what's currently on my terminal (recent commands, file contents, errors, output)\n"+
								"3. Call `terminal_get_history` if you need to understand what sequence of commands I ran\n"+
								"4. Use that context to answer the question or help with the task as if you can see my terminal.\n\n"+
								"IMPORTANT: Do NOT read session.json or hosts.json directly — always use the MCP tools.\n"+
								"Do NOT assume the user is asking about their local machine — all context is remote.",
							task,
						),
					},
				},
			},
		}, nil

	case "host-lookup":
		hostName := args["host_name"]
		var text string
		if hostName != "" {
			text = fmt.Sprintf(
				"Look up the SSH host matching '%s' from my shellport inventory.\n\n"+
					"Follow these steps:\n"+
					"1. Call `hosts_list` — retrieve all saved hosts\n"+
					"2. Find the host matching '%s' (match by label, ID, or partial hostname)\n"+
					"3. Call `hosts_get` with that host's exact ID — get full connection details\n"+
					"4. Show me: host address, user, port, identity file, tags, notes, and the exact connect command.\n\n"+
					"Do NOT run shellport CLI commands — use the MCP tools only.",
				hostName, hostName,
			)
		} else {
			text = "Show me all my saved SSH hosts from the shellport inventory.\n\n" +
				"Follow these steps:\n" +
				"1. Call `hosts_list` — get the full list of saved hosts\n" +
				"2. Present them clearly: label, ID, user@host:port, tags, and notes\n" +
				"3. To see full details for any specific host, call `hosts_get` with its ID.\n\n" +
				"Do NOT run shellport CLI commands — use the MCP tools only."
		}
		return GetPromptResult{
			Description: "SSH host lookup",
			Messages: []PromptMessage{
				{
					Role:    "user",
					Content: ContentBlock{Type: "text", Text: text},
				},
			},
		}, nil

	default:
		return GetPromptResult{}, fmt.Errorf("prompt not found: %s", name)
	}
}
