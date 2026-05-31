import { addEdge, type Connection, type Edge as FlowEdge, type Node as FlowNode, type EdgeChange, type NodeChange, applyEdgeChanges, applyNodeChanges } from 'reactflow';
import type { Edge as WorkflowEdge, Node as WorkflowNode, Workflow } from '../../api';

export function toFlowNodes(nodes: WorkflowNode[]): FlowNode[] {
  return nodes.map((node) => ({
    id: node.id,
    type: 'workflowNode',
    position: node.position,
    data: {
      label: node.label ?? node.type,
      typeName: node.type,
      params: node.params ?? {},
      inputs: node.inputs ?? [],
      outputs: node.outputs ?? [],
      status: node.status ?? 'idle',
    },
  }));
}

export function toFlowEdges(edges: Workflow['edges']): FlowEdge[] {
  return edges.map((edge) => ({
    id: edge.id,
    source: edge.sourceNode,
    target: edge.targetNode,
    sourceHandle: edge.sourcePort,
    targetHandle: edge.targetPort,
    animated: true,
  }));
}

export function toWorkflowNodes(nodes: FlowNode[]): WorkflowNode[] {
  return nodes.map((node) => ({
    id: node.id,
    type: String(node.data?.typeName ?? 'command'),
    label: String(node.data?.label ?? node.id),
    position: { x: node.position.x, y: node.position.y },
    inputs: (node.data?.inputs as WorkflowNode['inputs']) ?? [],
    outputs: (node.data?.outputs as WorkflowNode['outputs']) ?? [],
    params: (node.data?.params as Record<string, unknown>) ?? {},
    status: (node.data?.status as WorkflowNode['status']) ?? 'idle',
  }));
}

export function toWorkflowEdges(edges: FlowEdge[]): WorkflowEdge[] {
  return edges.map((edge) => ({
    id: edge.id,
    sourceNode: edge.source,
    sourcePort: edge.sourceHandle ?? 'out',
    targetNode: edge.target,
    targetPort: edge.targetHandle ?? 'in',
  }));
}

export function applyNodeEdgeChanges(
  nodes: FlowNode[],
  edges: FlowEdge[],
  nodeChanges: NodeChange[] = [],
  edgeChanges: EdgeChange[] = [],
) {
  return {
    nodes: applyNodeChanges(nodeChanges, nodes),
    edges: applyEdgeChanges(edgeChanges, edges),
  };
}

export function connectEdge(connection: Connection, edges: FlowEdge[]) {
  return addEdge({ ...connection, id: `edge_${Date.now()}`, animated: true }, edges);
}
