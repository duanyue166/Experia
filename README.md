# Experia

Experia is an AI-native scientific workflow platform for building, editing, and executing DAG-based research workflows.

## MVP overview

Experia provides a compact but end-to-end workflow studio for scientific analysis tasks:

- build workflows as a DAG
- edit node parameters in a visual graph editor
- import/export workflow JSON
- save workflows to local persistent storage
- run workflows through a minimal execution engine
- inspect execution history in the UI
- prepare workflows for future AI-assisted generation

## Repository layout

- `cmd/api` — HTTP API server
- `cmd/executor` — executor bootstrap placeholder
- `internal/workflow/ir` — shared workflow IR and validation
- `internal/workflow/store` — file-backed workflow and execution persistence
- `internal/workflow/execution` — minimal DAG runner and execution record types
- `frontend` — React + TypeScript UI built with Vite and React Flow
- `docs/mvp/plan.md` — MVP strategy and implementation plan
- `samples` — example workflow fixtures
- `scripts` — convenience startup scripts

## Requirements

- Go 1.22+
- Node.js 20+
- pnpm 10+

## Quick start

### 1. Start the backend API

```bash
go run ./cmd/api
```

The API defaults to `http://localhost:8080`.

### 2. Start the frontend

```bash
cd frontend
pnpm install
pnpm dev
```

The UI defaults to `http://localhost:5173`.

### 3. Open the app

- Frontend: `http://localhost:5173`
- API health check: `http://localhost:8080/healthz`

## Environment variables

### Backend

- `EXPERIA_DATA_DIR` — optional data directory for workflow and execution storage

### Frontend

- `VITE_API_BASE_URL` — API base URL, defaults to `http://localhost:8080`

Create a `frontend/.env` file if you want to override the API URL:

```bash
VITE_API_BASE_URL=http://localhost:8080
```

## API overview

### Workflows

- `GET /api/workflows` — list workflows
- `POST /api/workflows` — create workflow
- `GET /api/workflows/{id}` — load a workflow
- `PUT /api/workflows/{id}` — update a workflow
- `POST /api/workflows/import` — import workflow JSON
- `GET /api/workflows/export/{id}` — export workflow JSON
- `POST /api/workflows/{id}/run` — run a workflow
- `GET /api/workflows/{id}/runs` — list execution records for a workflow

### Executions

- `GET /api/executions` — list all execution records
- `GET /api/executions/{id}` — get a single execution record

## Example workflow

A ready-to-import example is provided in `samples/workflows/csv-transform-plot.json`.

## Data storage

By default, Experia stores data under `data/`:

- `data/workflows.json` — workflow registry
- `data/executions.json` — execution history

You can override the base directory using `EXPERIA_DATA_DIR`.

## Current MVP features

- visual workflow editor with drag-and-drop nodes
- node templates for common scientific workflow steps
- node parameter editing
- node connection editing
- workflow save/load
- workflow import/export
- add-node shortcuts
- execution history panel
- minimal DAG execution simulation
- local file persistence
- frontend/backend API integration
- React Flow based canvas
- pnpm-based frontend toolchain

## What is intentionally out of scope for MVP

- distributed execution
- Kubernetes deployment
- cloud multi-tenancy
- realtime collaborative editing
- plugin marketplace
- auto-tuning / autonomous agent debugging
- notebook system replacement

## Development notes

- The backend execution engine currently simulates node completion in topological order.
- The architecture is designed so the simulated runner can later be replaced with real command execution.
- The frontend uses shared workflow JSON shape so the graph editor and storage layer stay aligned.

## Suggested demo flow

1. Open the frontend.
2. Import the sample workflow.
3. Drag nodes around.
4. Edit a node's params.
5. Add a new node template.
6. Save the canvas.
7. Run the workflow.
8. Inspect the execution history.
9. Export the workflow JSON.

## Final MVP feature list

### Workflow modeling

- workflow IR schema
- nodes, edges, params, metadata
- validation and serialization

### Workflow editor

- workflow list
- create/select workflow
- drag-and-drop graph canvas
- add-node templates
- node selection and editing
- connection editing
- save canvas to backend

### Persistence and exchange

- local file-backed storage
- workflow import/export
- execution history storage

### Execution

- DAG validation
- topological execution order
- simulated run records
- per-workflow run history

### AI-ready foundation

- structured workflow representation
- node templates suited for AI generation
- schema-compatible frontend/backend contract

## Scripts

### Backend

```bash
go run ./cmd/api
```

### Frontend

```bash
cd frontend
pnpm install
pnpm dev
```

### Optional build check

```bash
cd frontend
pnpm build
```
