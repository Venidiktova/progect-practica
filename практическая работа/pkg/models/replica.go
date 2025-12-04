package models

type ReplicaInfo struct {
	ID        string `json:"id"`
	PID       int    `json:"pid"`
	StartTime string `json:"start_time"`
	CmdPath   string `json:"cmd_path"`
	Agent     string `json:"agent,omitempty"`
}
