package ir

import "time"

type Workflow struct {
	Version   string            `json:"version"`
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Nodes     []Node            `json:"nodes"`
	Edges     []Edge            `json:"edges"`
	Metadata  map[string]any    `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"createdAt,omitempty"`
	UpdatedAt time.Time         `json:"updatedAt,omitempty"`
}

type Node struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Label    string         `json:"label,omitempty"`
	Inputs   []Port         `json:"inputs,omitempty"`
	Outputs  []Port         `json:"outputs,omitempty"`
	Params   map[string]any `json:"params,omitempty"`
	Position Position       `json:"position"`
	Status   NodeStatus     `json:"status,omitempty"`
}

type Port struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

type Edge struct {
	ID         string `json:"id"`
	SourceNode string `json:"sourceNode"`
	SourcePort string `json:"sourcePort"`
	TargetNode string `json:"targetNode"`
	TargetPort string `json:"targetPort"`
}

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type NodeStatus string

const (
	NodeStatusIdle      NodeStatus = "idle"
	NodeStatusRunning   NodeStatus = "running"
	NodeStatusSucceeded NodeStatus = "succeeded"
	NodeStatusFailed    NodeStatus = "failed"
)

type NodeType string

const (
	NodeTypeCommand   NodeType = "command"
	NodeTypeCSVReader NodeType = "csv_reader"
	NodeTypeTransform NodeType = "transform"
	NodeTypePlot      NodeType = "plot"
)
