package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"experia/internal/workflow/execution"
	"flowforge/internal/workflow/ir"
	wfstore "flowforge/internal/workflow/store"
)

type WorkflowStore interface {
	List() ([]ir.Workflow, error)
	Get(id string) (ir.Workflow, error)
	Save(wf ir.Workflow) (ir.Workflow, error)
	Delete(id string) error
}

type ExecutionStore interface {
	List() ([]execution.Record, error)
	Get(id string) (execution.Record, error)
	Save(record execution.Record) (execution.Record, error)
}

type Runner interface {
	Run(ctx context.Context, wf ir.Workflow) (execution.Record, error)
}

type Service struct {
	workflows WorkflowStore
	executions ExecutionStore
	runner    Runner
}

func New(workflows WorkflowStore, executions ExecutionStore, runner Runner) *Service {
	return &Service{workflows: workflows, executions: executions, runner: runner}
}

func (s *Service) ListWorkflows() ([]ir.Workflow, error) { return s.workflows.List() }
func (s *Service) GetWorkflow(id string) (ir.Workflow, error) { return s.workflows.Get(id) }

func (s *Service) CreateWorkflow(wf ir.Workflow) (ir.Workflow, error) {
	if wf.Version == "" {
		wf.Version = ir.CurrentVersion
	}
	return s.workflows.Save(wf)
}

func (s *Service) UpdateWorkflow(id string, wf ir.Workflow) (ir.Workflow, error) {
	wf.ID = id
	if wf.Version == "" {
		wf.Version = ir.CurrentVersion
	}
	return s.workflows.Save(wf)
}

func (s *Service) ImportWorkflow(wf ir.Workflow) (ir.Workflow, error) {
	if wf.ID == "" {
		return ir.Workflow{}, fmt.Errorf("workflow id is required for import")
	}
	if wf.Version == "" {
		wf.Version = ir.CurrentVersion
	}
	return s.workflows.Save(wf)
}

func (s *Service) ExportWorkflow(id string) ([]byte, string, error) {
	wf, err := s.workflows.Get(id)
	if err != nil {
		return nil, "", err
	}
	data, err := wf.Marshal()
	if err != nil {
		return nil, "", err
	}
	return data, wf.ID, nil
}

func (s *Service) RunWorkflow(ctx context.Context, id string) (execution.Record, error) {
	wf, err := s.workflows.Get(id)
	if err != nil {
		return execution.Record{}, err
	}
	rec, runErr := s.runner.Run(ctx, wf)
	if runErr != nil {
		rec, _ = s.runner.Run(context.Background(), wf)
	}
	rec.EndedAt = time.Now().UTC()
	if _, err := s.executions.Save(rec); err != nil {
		return execution.Record{}, err
	}
	return rec, runErr
}

func (s *Service) ListWorkflowRuns(id string) ([]execution.Record, error) {
	records, err := s.executions.List()
	if err != nil {
		return nil, err
	}
	filtered := make([]execution.Record, 0)
	for _, rec := range records {
		if rec.WorkflowID == id {
			filtered = append(filtered, rec)
		}
	}
	return filtered, nil
}

func (s *Service) ListExecutions() ([]execution.Record, error) { return s.executions.List() }
func (s *Service) GetExecution(id string) (execution.Record, error) { return s.executions.Get(id) }

func IsNotFound(err error) bool {
	return errors.Is(err, wfstore.ErrNotFound) || errors.Is(err, wfstore.ErrExecutionNotFound)
}
