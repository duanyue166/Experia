# Experia Backend API

Base URL: `http://localhost:8080`

## Conventions

- All responses are JSON unless otherwise noted.
- Validation errors return `400 Bad Request` with payload:

```json
{ "error": "message" }
```

- Missing resources return `404 Not Found` with payload:

```json
{ "error": "workflow not found" }
```

---

## Health

### `GET /healthz`

Returns API liveness.

**Response 200**

```json
{ "status": "ok" }
```

---

## Workflows

A workflow is stored as a DAG document with:

- `version`
- `id`
- `name`
- `nodes`
- `edges`
- `metadata`
- timestamps

### Workflow object

```json
{
  "version": "0.1.0",
  "id": "wf_001",
  "name": "example",
  "nodes": [],
  "edges": [],
  "metadata": {},
  "createdAt": "2026-05-29T12:00:00Z",
  "updatedAt": "2026-05-29T12:00:00Z"
}
```

### Node object

```json
{
  "id": "node_001",
  "type": "command",
  "label": "Command",
  "inputs": [],
  "outputs": [],
  "params": { "command": "echo hello" },
  "position": { "x": 100, "y": 120 },
  "status": "idle"
}
```

### Edge object

```json
{
  "id": "edge_001",
  "sourceNode": "node_001",
  "sourcePort": "out",
  "targetNode": "node_002",
  "targetPort": "in"
}
```

### `GET /api/workflows`

List workflows sorted by `updatedAt` descending.

**Response 200**

```json
[
  {
    "version": "0.1.0",
    "id": "wf_001",
    "name": "example",
    "nodes": [],
    "edges": [],
    "metadata": {}
  }
]
```

### `POST /api/workflows`

Create a workflow.

**Request body**

```json
{
  "version": "0.1.0",
  "id": "wf_001",
  "name": "example",
  "nodes": [],
  "edges": [],
  "metadata": {}
}
```

**Response 201**

Returns the saved workflow.

### `GET /api/workflows/{id}`

Fetch a workflow by ID.

**Response 200**

Returns the workflow document.

### `PUT /api/workflows/{id}`

Replace a workflow by ID.

**Request body**

Same shape as `POST /api/workflows`.

**Response 200**

Returns the updated workflow.

### `POST /api/workflows/import`

Import a workflow JSON document.

**Response 201**

Returns the saved workflow.

### `GET /api/workflows/export/{id}`

Export a workflow JSON document.

**Response 200**

- `Content-Type: application/json`
- `Content-Disposition: attachment; filename=workflow-{id}.json`

### `POST /api/workflows/{id}/run`

Run a workflow using the current executor.

**Response 202**

```json
{
  "id": "run_001",
  "workflowId": "wf_001",
  "status": "succeeded",
  "startedAt": "2026-05-29T12:00:00Z",
  "endedAt": "2026-05-29T12:00:01Z",
  "nodeResults": []
}
```

### `GET /api/workflows/{id}/runs`

List execution records for a workflow.

**Response 200**

Returns a JSON array of execution records.

---

## Executions

### `GET /api/executions`

List all execution records.

### `GET /api/executions/{id}`

Fetch a single execution record.

**Response 200**

Returns an execution record.

---

## Validation rules

The backend validates:

- workflow ID, name, and version must be present
- each node must have an ID and type
- node IDs must be unique
- each edge must reference existing nodes
- each edge must reference existing ports

---

## Local storage

Defaults:

- workflows: `data/workflows.json`
- executions: `data/executions.json`

Override with:

- `FLOWFORGE_DATA_DIR`
- `FLOWFORGE_EXECUTIONS_FILE`
