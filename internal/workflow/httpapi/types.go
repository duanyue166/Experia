package httpapi

import "experia/internal/workflow/ir"

type workflowPayload struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Version  string         `json:"version"`
	Nodes    []ir.Node      `json:"nodes"`
	Edges    []ir.Edge      `json:"edges"`
	Metadata map[string]any `json:"metadata"`
}

func (p workflowPayload) toWorkflow() ir.Workflow {
	return ir.Workflow{
		ID:       p.ID,
		Name:     p.Name,
		Version:  p.Version,
		Nodes:    p.Nodes,
		Edges:    p.Edges,
		Metadata: p.Metadata,
	}
}
