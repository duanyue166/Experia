package ir

import (
	"encoding/json"
	"errors"
	"fmt"
)

const CurrentVersion = "0.1.0"

func NewWorkflow(id, name string) Workflow {
	return Workflow{
		Version:  CurrentVersion,
		ID:       id,
		Name:     name,
		Nodes:    []Node{},
		Edges:    []Edge{},
		Metadata: map[string]any{},
	}
}

func (w Workflow) Validate() error {
	if w.ID == "" {
		return errors.New("workflow id is required")
	}
	if w.Name == "" {
		return errors.New("workflow name is required")
	}
	if w.Version == "" {
		return errors.New("workflow version is required")
	}

	nodeIDs := make(map[string]struct{}, len(w.Nodes))
	portIndex := make(map[string]map[string]struct{}, len(w.Nodes))
	for i, n := range w.Nodes {
		if n.ID == "" {
			return fmt.Errorf("node[%d] id is required", i)
		}
		if n.Type == "" {
			return fmt.Errorf("node[%d] type is required", i)
		}
		if _, exists := nodeIDs[n.ID]; exists {
			return fmt.Errorf("duplicate node id: %s", n.ID)
		}
		nodeIDs[n.ID] = struct{}{}
		portIndex[n.ID] = make(map[string]struct{})

		for _, p := range n.Inputs {
			if p.ID == "" {
				return fmt.Errorf("node[%s] input port id is required", n.ID)
			}
			portIndex[n.ID][p.ID] = struct{}{}
		}
		for _, p := range n.Outputs {
			if p.ID == "" {
				return fmt.Errorf("node[%s] output port id is required", n.ID)
			}
			portIndex[n.ID][p.ID] = struct{}{}
		}
	}

	for i, e := range w.Edges {
		if e.ID == "" {
			return fmt.Errorf("edge[%d] id is required", i)
		}
		if _, ok := nodeIDs[e.SourceNode]; !ok {
			return fmt.Errorf("edge[%d] references missing source node: %s", i, e.SourceNode)
		}
		if _, ok := nodeIDs[e.TargetNode]; !ok {
			return fmt.Errorf("edge[%d] references missing target node: %s", i, e.TargetNode)
		}
		if _, ok := portIndex[e.SourceNode][e.SourcePort]; !ok {
			return fmt.Errorf("edge[%d] references missing source port: %s.%s", i, e.SourceNode, e.SourcePort)
		}
		if _, ok := portIndex[e.TargetNode][e.TargetPort]; !ok {
			return fmt.Errorf("edge[%d] references missing target port: %s.%s", i, e.TargetNode, e.TargetPort)
		}
	}

	return nil
}

func (w Workflow) Marshal() ([]byte, error) {
	if err := w.Validate(); err != nil {
		return nil, err
	}
	return json.MarshalIndent(w, "", "  ")
}

func UnmarshalWorkflow(data []byte) (Workflow, error) {
	var wf Workflow
	if err := json.Unmarshal(data, &wf); err != nil {
		return Workflow{}, err
	}
	if wf.Metadata == nil {
		wf.Metadata = map[string]any{}
	}
	if wf.Nodes == nil {
		wf.Nodes = []Node{}
	}
	if wf.Edges == nil {
		wf.Edges = []Edge{}
	}
	return wf, wf.Validate()
}
