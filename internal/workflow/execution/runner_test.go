package execution

import (
	"context"
	"testing"

	"experia/internal/workflow/ir"
)

func TestRunnerRunSucceedsOnLinearWorkflow(t *testing.T) {
	wf := ir.NewWorkflow("wf_001", "example")
	wf.Nodes = []ir.Node{
		{ID: "node_1", Type: "command", Inputs: []ir.Port{{ID: "in", Name: "in"}}, Outputs: []ir.Port{{ID: "out", Name: "out"}}, Position: ir.Position{X: 0, Y: 0}},
		{ID: "node_2", Type: "command", Inputs: []ir.Port{{ID: "in", Name: "in"}}, Outputs: []ir.Port{{ID: "out", Name: "out"}}, Position: ir.Position{X: 100, Y: 0}},
	}
	wf.Edges = []ir.Edge{{ID: "edge_1", SourceNode: "node_1", SourcePort: "out", TargetNode: "node_2", TargetPort: "in"}}

	rec, err := NewRunner().Run(context.Background(), wf)
	if err != nil {
		t.Fatalf("run workflow: %v", err)
	}
	if rec.Status != StatusSucceeded {
		t.Fatalf("expected status succeeded, got %s", rec.Status)
	}
	if len(rec.NodeResults) != 2 {
		t.Fatalf("expected 2 node results, got %d", len(rec.NodeResults))
	}
}

func TestRunnerRunRejectsCycles(t *testing.T) {
	wf := ir.NewWorkflow("wf_001", "example")
	wf.Nodes = []ir.Node{
		{ID: "node_1", Type: "command", Inputs: []ir.Port{{ID: "in", Name: "in"}}, Outputs: []ir.Port{{ID: "out", Name: "out"}}, Position: ir.Position{X: 0, Y: 0}},
		{ID: "node_2", Type: "command", Inputs: []ir.Port{{ID: "in", Name: "in"}}, Outputs: []ir.Port{{ID: "out", Name: "out"}}, Position: ir.Position{X: 100, Y: 0}},
	}
	wf.Edges = []ir.Edge{
		{ID: "edge_1", SourceNode: "node_1", SourcePort: "out", TargetNode: "node_2", TargetPort: "in"},
		{ID: "edge_2", SourceNode: "node_2", SourcePort: "out", TargetNode: "node_1", TargetPort: "in"},
	}

	if _, err := NewRunner().Run(context.Background(), wf); err == nil {
		t.Fatalf("expected cycle validation error")
	}
}
