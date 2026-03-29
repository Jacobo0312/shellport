package model

import "time"

// Host represents a saved SSH host entry.
type Host struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Host         string   `json:"host"`
	User         string   `json:"user"`
	Port         string   `json:"port"`
	IdentityFile string   `json:"identity_file"`
	Tags         []string `json:"tags"`
	Note         string   `json:"note"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

// HostsFile is the top-level structure for the hosts.json file.
type HostsFile struct {
	Hosts []Host `json:"hosts"`
}

// Session represents an active SSH session's state.
type Session struct {
	Active         bool      `json:"active"`
	ConnectedAt    time.Time `json:"connected_at"`
	Host           string    `json:"host"`
	User           string    `json:"user,omitempty"`
	Port           string    `json:"port"`
	SSHCommand     string    `json:"ssh_command"`
	OutputLines    []string  `json:"output_lines"`
	CommandHistory []Command `json:"command_history"`
	LastUpdated    time.Time `json:"last_updated"`
	CurrentDir     string    `json:"current_directory,omitempty"`
	LastCommand    string    `json:"last_command,omitempty"`
}

// Command represents a single command executed during an SSH session.
type Command struct {
	Cmd string    `json:"cmd"`
	At  time.Time `json:"at"`
}
