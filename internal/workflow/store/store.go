package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"experia/internal/workflow/execution"
	"flowforge/internal/workflow/ir"
)

var ErrNotFound = errors.New("workflow not found")
var ErrExecutionNotFound = errors.New("execution not found")

type Store interface {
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

type FileStore struct {
	mu   sync.RWMutex
	path string
}

type FileExecutionStore struct {
	mu   sync.RWMutex
	path string
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func NewFileExecutionStore(path string) *FileExecutionStore {
	return &FileExecutionStore{path: path}
}

func (s *FileStore) List() ([]ir.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readAll()
}

func (s *FileStore) Get(id string) (ir.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all, err := s.readAll()
	if err != nil {
		return ir.Workflow{}, err
	}
	for _, wf := range all {
		if wf.ID == id {
			return wf, nil
		}
	}
	return ir.Workflow{}, ErrNotFound
}

func (s *FileStore) Save(wf ir.Workflow) (ir.Workflow, error) {
	if err := wf.Validate(); err != nil {
		return ir.Workflow{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := s.readAll()
	if err != nil {
		return ir.Workflow{}, err
	}

	now := time.Now().UTC()
	var createdAt time.Time
	for _, existing := range all {
		if existing.ID == wf.ID {
			createdAt = existing.CreatedAt
			break
		}
	}
	if createdAt.IsZero() {
		createdAt = now
	}
	wf.CreatedAt = createdAt
	wf.UpdatedAt = now

	updated := false
	for i := range all {
		if all[i].ID == wf.ID {
			all[i] = wf
			updated = true
			break
		}
	}
	if !updated {
		all = append(all, wf)
	}

	if err := s.writeAll(all); err != nil {
		return ir.Workflow{}, err
	}
	return wf, nil
}

func (s *FileStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := s.readAll()
	if err != nil {
		return err
	}

	filtered := all[:0]
	removed := false
	for _, wf := range all {
		if wf.ID == id {
			removed = true
			continue
		}
		filtered = append(filtered, wf)
	}
	if !removed {
		return ErrNotFound
	}
	return s.writeAll(filtered)
}

func (s *FileStore) readAll() ([]ir.Workflow, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []ir.Workflow{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []ir.Workflow{}, nil
	}
	var payload struct {
		Workflows []ir.Workflow `json:"workflows"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if payload.Workflows == nil {
		payload.Workflows = []ir.Workflow{}
	}
	return payload.Workflows, nil
}

func (s *FileStore) writeAll(workflows []ir.Workflow) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	sort.Slice(workflows, func(i, j int) bool { return workflows[i].UpdatedAt.After(workflows[j].UpdatedAt) })

	data, err := json.MarshalIndent(struct {
		Workflows []ir.Workflow `json:"workflows"`
	}{Workflows: workflows}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path, data, 0o644); err != nil {
		return fmt.Errorf("write workflows: %w", err)
	}
	return nil
}

func (s *FileExecutionStore) List() ([]execution.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readAllExecutions()
}

func (s *FileExecutionStore) Get(id string) (execution.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all, err := s.readAllExecutions()
	if err != nil {
		return execution.Record{}, err
	}
	for _, rec := range all {
		if rec.ID == id {
			return rec, nil
		}
	}
	return execution.Record{}, ErrExecutionNotFound
}

func (s *FileExecutionStore) Save(record execution.Record) (execution.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := s.readAllExecutions()
	if err != nil {
		return execution.Record{}, err
	}

	if record.ID == "" {
		record.ID = fmt.Sprintf("run_%d", time.Now().UnixNano())
	}
	if record.StartedAt.IsZero() {
		record.StartedAt = time.Now().UTC()
	}

	updated := false
	for i := range all {
		if all[i].ID == record.ID {
			all[i] = record
			updated = true
			break
		}
	}
	if !updated {
		all = append(all, record)
	}

	if err := s.writeAllExecutions(all); err != nil {
		return execution.Record{}, err
	}
	return record, nil
}

func (s *FileExecutionStore) readAllExecutions() ([]execution.Record, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []execution.Record{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []execution.Record{}, nil
	}
	var payload struct {
		Records []execution.Record `json:"records"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return payload.Records, nil
}

func (s *FileExecutionStore) writeAllExecutions(records []execution.Record) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	sort.Slice(records, func(i, j int) bool { return records[i].StartedAt.After(records[j].StartedAt) })
	data, err := json.MarshalIndent(struct {
		Records []execution.Record `json:"records"`
	}{Records: records}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}
