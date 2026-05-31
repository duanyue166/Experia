export type WorkflowStatus = 'idle' | 'running' | 'succeeded' | 'failed';

export type Position = {
  x: number;
  y: number;
};

export type Port = {
  id: string;
  name: string;
  type?: string;
};

export type Node = {
  id: string;
  type: string;
  label?: string;
  inputs?: Port[];
  outputs?: Port[];
  params?: Record<string, unknown>;
  position: Position;
  status?: WorkflowStatus;
};

export type Edge = {
  id: string;
  sourceNode: string;
  sourcePort: string;
  targetNode: string;
  targetPort: string;
};

export type Workflow = {
  version: string;
  id: string;
  name: string;
  nodes: Node[];
  edges: Edge[];
  metadata?: Record<string, unknown>;
  createdAt?: string;
  updatedAt?: string;
};

export type ExecutionStatus = 'queued' | 'running' | 'succeeded' | 'failed';

export type ExecutionNodeResult = {
  nodeId: string;
  status: ExecutionStatus;
  stdout?: string;
  stderr?: string;
  startedAt?: string;
  endedAt?: string;
};

export type ExecutionRecord = {
  id: string;
  workflowId: string;
  status: ExecutionStatus;
  startedAt: string;
  endedAt?: string;
  nodeResults: ExecutionNodeResult[];
  error?: string;
  metadata?: Record<string, unknown>;
};

const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${baseUrl}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    ...init,
  });

  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || `Request failed with status ${response.status}`);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

export function listWorkflows() {
  return request<Workflow[]>('/api/workflows');
}

export function getWorkflow(id: string) {
  return request<Workflow>(`/api/workflows/${encodeURIComponent(id)}`);
}

export function createWorkflow(workflow: Workflow) {
  return request<Workflow>('/api/workflows', {
    method: 'POST',
    body: JSON.stringify(workflow),
  });
}

export function updateWorkflow(id: string, workflow: Workflow) {
  return request<Workflow>(`/api/workflows/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify(workflow),
  });
}

export function importWorkflow(workflow: Workflow) {
  return request<Workflow>('/api/workflows/import', {
    method: 'POST',
    body: JSON.stringify(workflow),
  });
}

export async function exportWorkflow(id: string) {
  const response = await fetch(`${baseUrl}/api/workflows/export/${encodeURIComponent(id)}`);
  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || `Export failed with status ${response.status}`);
  }
  return response.text();
}

export function runWorkflow(id: string) {
  return request<ExecutionRecord>(`/api/workflows/${encodeURIComponent(id)}/run`, {
    method: 'POST',
  });
}

export function listExecutions() {
  return request<ExecutionRecord[]>('/api/executions');
}

export function listWorkflowExecutions(id: string) {
  return request<ExecutionRecord[]>(`/api/workflows/${encodeURIComponent(id)}/runs`);
}

export function toEditableNodeLabel(node: Node) {
  return node.label ?? node.type;
}
