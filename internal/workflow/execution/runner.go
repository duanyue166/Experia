package execution

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"experia/internal/workflow/ir"
)

type Runner struct{}

func NewRunner() *Runner { return &Runner{} }

func (r *Runner) Run(ctx context.Context, wf ir.Workflow) (Record, error) {
	if err := wf.Validate(); err != nil {
		return Record{}, err
	}

	rec := Record{
		ID:         fmt.Sprintf("run_%d", time.Now().UnixNano()),
		WorkflowID: wf.ID,
		Status:     StatusRunning,
		StartedAt:  time.Now().UTC(),
		NodeResults: make([]NodeResult, 0, len(wf.Nodes)),
		Metadata:   map[string]any{"mode": "simulated"},
	}

	order, err := topoSort(wf)
	if err != nil {
		rec.Status = StatusFailed
		rec.Error = err.Error()
		rec.EndedAt = time.Now().UTC()
		return rec, err
	}

	for _, nodeID := range order {
		select {
		case <-ctx.Done():
			rec.Status = StatusFailed
			rec.Error = ctx.Err().Error()
			rec.EndedAt = time.Now().UTC()
			return rec, ctx.Err()
		default:
		}
		rec.NodeResults = append(rec.NodeResults, NodeResult{
			NodeID:    nodeID,
			Status:    StatusSucceeded,
			Stdout:    fmt.Sprintf("node %s executed successfully", nodeID),
			StartedAt: time.Now().UTC(),
			EndedAt:   time.Now().UTC(),
		})
	}

	rec.Status = StatusSucceeded
	rec.EndedAt = time.Now().UTC()
	return rec, nil
}

func topoSort(wf ir.Workflow) ([]string, error) {
	inDegree := make(map[string]int, len(wf.Nodes))
	graph := make(map[string][]string, len(wf.Nodes))
	for _, node := range wf.Nodes {
		inDegree[node.ID] = 0
	}
	for _, edge := range wf.Edges {
		graph[edge.SourceNode] = append(graph[edge.SourceNode], edge.TargetNode)
		inDegree[edge.TargetNode]++
	}

	queue := make([]string, 0, len(inDegree))
	for id, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, id)
		}
	}
	sort.Strings(queue)

	order := make([]string, 0, len(inDegree))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, id)
		for _, next := range graph[id] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
				sort.Strings(queue)
			}
		}
	}

	if len(order) != len(inDegree) {
		return nil, errors.New("workflow has cycles")
	}
	return order, nil
}
