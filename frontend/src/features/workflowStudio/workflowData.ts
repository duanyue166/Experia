import type { Workflow } from '../../api';

export type NodeDraft = {
  label: string;
  typeName: string;
  paramsText: string;
};

export type NodeTemplate = {
  typeName: string;
  label: string;
  params: Record<string, unknown>;
  inputs: { id: string; name: string }[];
  outputs: { id: string; name: string }[];
};

export const nodeTemplates: NodeTemplate[] = [
  { typeName: 'csv_reader', label: 'CSV Reader', params: { path: 'input.csv' }, inputs: [], outputs: [{ id: 'out', name: 'data' }] },
  { typeName: 'transform', label: 'Transform', params: { operation: 'normalize' }, inputs: [{ id: 'in', name: 'input' }], outputs: [{ id: 'out', name: 'clean' }] },
  { typeName: 'plot', label: 'Plot', params: { chart: 'scatter' }, inputs: [{ id: 'in', name: 'input' }], outputs: [] },
  { typeName: 'command', label: 'Command', params: { command: 'echo hello' }, inputs: [{ id: 'in', name: 'input' }], outputs: [{ id: 'out', name: 'output' }] },
];

export const sampleWorkflow: Workflow = {
  version: '0.1.0',
  id: 'wf_sample_csv_plot',
  name: 'CSV → Transform → Plot',
  nodes: [
    {
      id: 'node_reader',
      type: 'csv_reader',
      label: 'CSV Reader',
      position: { x: 80, y: 120 },
      inputs: [],
      outputs: [{ id: 'out', name: 'data' }],
      params: { path: 'input.csv' },
      status: 'idle',
    },
    {
      id: 'node_transform',
      type: 'transform',
      label: 'Transform',
      position: { x: 360, y: 120 },
      inputs: [{ id: 'in', name: 'input' }],
      outputs: [{ id: 'out', name: 'clean' }],
      params: { operation: 'normalize' },
      status: 'idle',
    },
    {
      id: 'node_plot',
      type: 'plot',
      label: 'Plot',
      position: { x: 640, y: 120 },
      inputs: [{ id: 'in', name: 'input' }],
      outputs: [],
      params: { chart: 'scatter' },
      status: 'idle',
    },
  ],
  edges: [
    { id: 'edge_1', sourceNode: 'node_reader', sourcePort: 'out', targetNode: 'node_transform', targetPort: 'in' },
    { id: 'edge_2', sourceNode: 'node_transform', sourcePort: 'out', targetNode: 'node_plot', targetPort: 'in' },
  ],
  metadata: { description: 'A starter workflow imported from the UI.' },
};
