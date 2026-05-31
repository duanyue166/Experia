package ir

import "testing"

func TestWorkflowValidate(t *testing.T) {
	wf := NewWorkflow("wf_001", "example")
	wf.Nodes = []Node{{
		ID:      "node_1",
		Type:    "command",
		Inputs:  []Port{{ID: "in", Name: "in"}},
		Outputs: []Port{{ID: "out", Name: "out"}},
		Position: Position{X: 0, Y: 0},
	}}
	wf.Edges = []Edge{{
		ID:         "edge_1",
		SourceNode: "node_1",
		SourcePort: "out",
		TargetNode: "node_1",
		TargetPort: "in",
	}}
	if err := wf.Validate(); err != nil {
		t.Fatalf("expected workflow to validate, got error: %v", err)
	}
}

func TestWorkflowValidateRejectsMissingWorkflowFields(t *testing.T) {
	cases := []struct {
		name string
		wf   Workflow
	}{
		{"missing id", Workflow{Name: "x", Version: CurrentVersion}},
		{"missing name", Workflow{ID: "wf", Version: CurrentVersion}},
		{"missing version", Workflow{ID: "wf", Name: "x"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.wf.Validate(); err == nil {
				t.Fatalf("expected validation error")
			}
		})
	}
}

func TestWorkflowValidateRejectsUnknownNodeReferences(t *testing.T) {
	wf := NewWorkflow("wf_001", "example")
	wf.Nodes = []Node{{
		ID:       "node_1",
		Type:     "command",
		Inputs:   []Port{{ID: "in", Name: "in"}},
		Outputs:  []Port{{ID: "out", Name: "out"}},
		Position: Position{X: 0, Y: 0},
	}}
	wf.Edges = []Edge{{
		ID:         "edge_1",
		SourceNode: "node_1",
		SourcePort: "out",
		TargetNode: "node_2",
		TargetPort: "in",
	}}
	if err := wf.Validate(); err == nil {
		t.Fatalf("expected validation error for missing target node")
	}
}
