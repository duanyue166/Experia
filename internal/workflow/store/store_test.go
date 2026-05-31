package store

import (
	"path/filepath"
	"testing"

	"experia/internal/workflow/execution"
	"flowforge/internal/workflow/ir"
)

func TestFileStoreSaveListGetDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflows.json")
	st := NewFileStore(path)

	wf := ir.NewWorkflow("wf_001", "example")
	wf.Nodes = []ir.Node{{ID: "node_1", Type: "command", Inputs: []ir.Port{{ID: "in", Name: "in"}}, Outputs: []ir.Port{{ID: "out", Name: "out"}}, Position: ir.Position{X: 0, Y: 0}}}
	wf.Edges = []ir.Edge{{ID: "edge_1", SourceNode: "node_1", SourcePort: "out", TargetNode: "node_1", TargetPort: "in"}}

	saved, err := st.Save(wf)
	if err != nil {
		t.Fatalf("save workflow: %v", err)
	}
	if saved.ID != wf.ID {
		t.Fatalf("unexpected workflow id: %s", saved.ID)
	}

	list, err := st.List()
	if err != nil {
		t.Fatalf("list workflows: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 workflow, got %d", len(list))
	}

	got, err := st.Get(wf.ID)
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if got.Name != wf.Name {
		t.Fatalf("unexpected workflow name: %s", got.Name)
	}

	if err := st.Delete(wf.ID); err != nil {
		t.Fatalf("delete workflow: %v", err)
	}
	if _, err := st.Get(wf.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestFileExecutionStoreSaveListGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "executions.json")
	st := NewFileExecutionStore(path)

	rec := execution.Record{WorkflowID: "wf_001", Status: execution.StatusSucceeded}
	saved, err := st.Save(rec)
	if err != nil {
		t.Fatalf("save execution: %v", err)
	}
	if saved.ID == "" {
		t.Fatalf("expected execution id to be generated")
	}

	list, err := st.List()
	if err != nil {
		t.Fatalf("list executions: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 execution, got %d", len(list))
	}

	got, err := st.Get(saved.ID)
	if err != nil {
		t.Fatalf("get execution: %v", err)
	}
	if got.WorkflowID != rec.WorkflowID {
		t.Fatalf("unexpected workflow id: %s", got.WorkflowID)
	}
}
