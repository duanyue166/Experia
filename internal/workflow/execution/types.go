package execution

import "time"

type Status string

const (
	StatusQueued   Status = "queued"
	StatusRunning  Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed   Status = "failed"
)

type NodeResult struct {
	NodeID   string    `json:"nodeId"`
	Status   Status    `json:"status"`
	Stdout   string    `json:"stdout,omitempty"`
	Stderr   string    `json:"stderr,omitempty"`
	StartedAt time.Time `json:"startedAt,omitempty"`
	EndedAt   time.Time `json:"endedAt,omitempty"`
}

type Record struct {
	ID         string                 `json:"id"`
	WorkflowID string                 `json:"workflowId"`
	Status     Status                 `json:"status"`
	StartedAt  time.Time              `json:"startedAt"`
	EndedAt    time.Time              `json:"endedAt,omitempty"`
	NodeResults []NodeResult          `json:"nodeResults"`
	Error      string                 `json:"error,omitempty"`
	Metadata   map[string]any         `json:"metadata,omitempty"`
}
