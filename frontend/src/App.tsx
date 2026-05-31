import { useEffect, useMemo, useState } from 'react';
import ReactFlow, { Background, Controls, MiniMap, type Connection, type Edge as FlowEdge, type Node as FlowNode } from 'reactflow';
import 'reactflow/dist/style.css';
import {
  createWorkflow,
  exportWorkflow,
  importWorkflow,
  listWorkflowExecutions,
  listWorkflows,
  runWorkflow,
  updateWorkflow,
  type ExecutionRecord,
  type Workflow,
} from './api';
import { WorkflowNodeCard } from './features/workflowStudio/WorkflowNodeCard';
import { nodeTemplates, sampleWorkflow, type NodeDraft } from './features/workflowStudio/workflowData';
import { connectEdge, toFlowEdges, toFlowNodes, toWorkflowEdges, toWorkflowNodes } from './features/workflowStudio/workflowMappers';

function formatParams(params: Record<string, unknown> | undefined) {
  return JSON.stringify(params ?? {}, null, 2);
}

function App() {
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [selectedId, setSelectedId] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionMessage, setActionMessage] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [draftName, setDraftName] = useState('');
  const [nodes, setNodes] = useState<FlowNode[]>([]);
  const [edges, setEdges] = useState<FlowEdge[]>([]);
  const [selectedNodeId, setSelectedNodeId] = useState<string>('');
  const [nodeDraft, setNodeDraft] = useState<NodeDraft>({ label: '', typeName: '', paramsText: '{}' });
  const [runs, setRuns] = useState<ExecutionRecord[]>([]);

  const selectedWorkflow = useMemo(() => workflows.find((workflow) => workflow.id === selectedId) ?? null, [workflows, selectedId]);
  const selectedNode = useMemo(() => nodes.find((node) => node.id === selectedNodeId) ?? null, [nodes, selectedNodeId]);

  const refresh = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await listWorkflows();
      setWorkflows(data);
      setSelectedId((current) => current || data[0]?.id || '');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load workflows');
    } finally {
      setLoading(false);
    }
  };

  const refreshRuns = async (workflowId: string) => {
    try {
      setRuns(await listWorkflowExecutions(workflowId));
    } catch {
      setRuns([]);
    }
  };

  useEffect(() => {
    void refresh();
  }, []);

  useEffect(() => {
    setDraftName(selectedWorkflow?.name ?? '');
    setNodes(selectedWorkflow ? toFlowNodes(selectedWorkflow.nodes) : []);
    setEdges(selectedWorkflow ? toFlowEdges(selectedWorkflow.edges) : []);
    setSelectedNodeId('');
    if (selectedWorkflow) void refreshRuns(selectedWorkflow.id);
    else setRuns([]);
  }, [selectedWorkflow]);

  useEffect(() => {
    if (!selectedNode) {
      setNodeDraft({ label: '', typeName: '', paramsText: '{}' });
      return;
    }
    setNodeDraft({
      label: String(selectedNode.data?.label ?? selectedNode.id),
      typeName: String(selectedNode.data?.typeName ?? 'command'),
      paramsText: formatParams((selectedNode.data?.params as Record<string, unknown>) ?? {}),
    });
  }, [selectedNode]);

  const handleNewWorkflow = async () => {
    setBusy(true);
    setActionMessage(null);
    try {
      const created = await createWorkflow({ version: '0.1.0', id: `wf_${Date.now()}`, name: 'Untitled workflow', nodes: [], edges: [], metadata: {} });
      setActionMessage(`Created ${created.id}`);
      await refresh();
      setSelectedId(created.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create workflow');
    } finally {
      setBusy(false);
    }
  };

  const handleImport = async () => {
    setBusy(true);
    setActionMessage(null);
    try {
      const imported = await importWorkflow(sampleWorkflow);
      setActionMessage(`Imported ${imported.id}`);
      await refresh();
      setSelectedId(imported.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to import workflow');
    } finally {
      setBusy(false);
    }
  };

  const handleExport = async () => {
    if (!selectedWorkflow) return;
    setBusy(true);
    setActionMessage(null);
    try {
      const json = await exportWorkflow(selectedWorkflow.id);
      setActionMessage(`Exported ${selectedWorkflow.id} (${json.length} bytes)`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to export workflow');
    } finally {
      setBusy(false);
    }
  };

  const handleRun = async () => {
    if (!selectedWorkflow) return;
    setBusy(true);
    setActionMessage(null);
    try {
      const record = await runWorkflow(selectedWorkflow.id);
      setActionMessage(`Run ${record.id} finished with ${record.status}`);
      await refreshRuns(selectedWorkflow.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to run workflow');
    } finally {
      setBusy(false);
    }
  };

  const handleSaveWorkflow = async () => {
    if (!selectedWorkflow) return;
    setBusy(true);
    setActionMessage(null);
    try {
      const updated = await updateWorkflow(selectedWorkflow.id, { ...selectedWorkflow, name: draftName || selectedWorkflow.name, nodes: toWorkflowNodes(nodes), edges: toWorkflowEdges(edges) });
      setActionMessage(`Saved ${updated.id}`);
      await refresh();
      setSelectedId(updated.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save workflow');
    } finally {
      setBusy(false);
    }
  };

  const handleSaveNodeDraft = () => {
    if (!selectedNode) return;
    let parsedParams: Record<string, unknown> = {};
    try {
      parsedParams = nodeDraft.paramsText.trim() ? JSON.parse(nodeDraft.paramsText) : {};
    } catch {
      setError('Node params must be valid JSON');
      return;
    }
    setNodes((current) => current.map((node) => (node.id === selectedNode.id ? { ...node, data: { ...node.data, label: nodeDraft.label || node.id, typeName: nodeDraft.typeName || 'command', params: parsedParams } } : node)));
    setError(null);
    setActionMessage(`Updated node ${selectedNode.id}`);
  };

  const handleAddNode = (template = nodeTemplates[0]) => {
    const nextIndex = nodes.length + 1;
    const newNode: FlowNode = {
      id: `node_${Date.now()}`,
      type: 'workflowNode',
      position: { x: 100 + nextIndex * 40, y: 100 + nextIndex * 20 },
      data: { label: template.label, typeName: template.typeName, params: template.params, inputs: template.inputs, outputs: template.outputs, status: 'idle' },
    };
    setNodes((current) => [...current, newNode]);
    setSelectedNodeId(newNode.id);
    setActionMessage(`Added ${newNode.id}`);
  };

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div>
          <p className="eyebrow">Experia MVP</p>
          <h1>Workflow Studio</h1>
          <p className="muted">Connected to the backend API for workflow persistence, import/export, execution, and graph editing.</p>
        </div>

        <nav className="nav-card">
          <button className="primary-button" onClick={() => void handleNewWorkflow()} disabled={busy}>New Workflow</button>
          <button className="secondary-button" onClick={() => void handleImport()} disabled={busy}>Import Sample Workflow</button>
          <button className="secondary-button" onClick={() => void refresh()} disabled={busy}>Refresh List</button>
        </nav>

        <section className="panel">
          <h2>Workflow Library</h2>
          {loading ? <p className="muted">Loading workflows...</p> : workflows.length === 0 ? <p className="muted">No workflows saved yet.</p> : <div className="workflow-list">{workflows.map((workflow) => (
            <button key={workflow.id} className={`workflow-item workflow-button ${workflow.id === selectedId ? 'selected' : ''}`} onClick={() => setSelectedId(workflow.id)}>
              <div>
                <strong>{workflow.name}</strong>
                <p className="muted">{workflow.id}</p>
              </div>
              <span className="status status-ready">saved</span>
            </button>
          ))}</div>}
        </section>
      </aside>

      <main className="workspace">
        <header className="topbar">
          <div>
            <p className="eyebrow">Editor</p>
            <h2>{selectedWorkflow?.name ?? 'Select a workflow'}</h2>
            <p className="muted">Backend: <code>http://localhost:8080</code></p>
          </div>
          <div className="topbar-actions">
            <button className="ghost-button" onClick={() => void handleExport()} disabled={!selectedWorkflow || busy}>Export</button>
            <button className="ghost-button" onClick={() => void handleRun()} disabled={!selectedWorkflow || busy}>Run</button>
            <button className="ghost-button" onClick={() => void handleSaveWorkflow()} disabled={!selectedWorkflow || busy}>Save Canvas</button>
          </div>
        </header>

        {error ? <div className="alert alert-error">{error}</div> : null}
        {actionMessage ? <div className="alert alert-success">{actionMessage}</div> : null}

        <section className="canvas-grid">
          <div className="canvas-card canvas-main">
            <div className="canvas-header">
              <div>
                <h3>Graph Canvas</h3>
                <p className="muted">Nodes can be dragged and connected. Save Canvas persists node positions, parameters, and edges to the backend.</p>
              </div>
              <div className="template-actions">
                {nodeTemplates.map((template) => (
                  <button key={template.typeName} className="secondary-button" onClick={() => handleAddNode(template)} disabled={!selectedWorkflow || busy}>Add {template.label}</button>
                ))}
              </div>
            </div>
            {selectedWorkflow ? (
              <div className="react-flow-wrapper">
                <ReactFlow
                  nodes={nodes}
                  edges={edges}
                  onNodesChange={() => {}}
                  onEdgesChange={() => {}}
                  onConnect={(connection: Connection) => setEdges((current) => connectEdge(connection, current))}
                  onNodeClick={(_, node) => setSelectedNodeId(node.id)}
                  nodeTypes={{ workflowNode: (props) => <WorkflowNodeCard {...props} selected={props.id === selectedNodeId} /> }}
                  fitView
                >
                  <Background />
                  <Controls />
                  <MiniMap />
                </ReactFlow>
              </div>
            ) : <p className="muted">No workflow selected.</p>}
          </div>

          <div className="canvas-card inspector">
            <h3>Inspector</h3>
            {selectedWorkflow ? (
              <>
                <label className="field">
                  <span>Workflow Name</span>
                  <input value={draftName} onChange={(event) => setDraftName(event.target.value)} />
                </label>

                <div className="inspector-section">
                  <h4>Selected Node</h4>
                  {selectedNode ? (
                    <>
                      <label className="field"><span>Label</span><input value={nodeDraft.label} onChange={(event) => setNodeDraft((current) => ({ ...current, label: event.target.value }))} /></label>
                      <label className="field"><span>Type</span><input value={nodeDraft.typeName} onChange={(event) => setNodeDraft((current) => ({ ...current, typeName: event.target.value }))} /></label>
                      <label className="field"><span>Params JSON</span><textarea rows={8} value={nodeDraft.paramsText} onChange={(event) => setNodeDraft((current) => ({ ...current, paramsText: event.target.value }))} /></label>
                      <button className="secondary-button" onClick={handleSaveNodeDraft}>Apply Node Changes</button>
                    </>
                  ) : <p className="muted">Click a node to edit its label, type, and params.</p>}
                </div>

                <div className="inspector-section">
                  <h4>Execution History</h4>
                  {runs.length === 0 ? <p className="muted">No runs yet.</p> : <div className="run-list">{runs.map((run) => <article key={run.id} className="run-card"><strong>{run.id}</strong><p className="muted">{run.status}</p><small>{run.startedAt}</small></article>)}</div>}
                </div>

                <dl>
                  <div><dt>Version</dt><dd>{selectedWorkflow.version}</dd></div>
                  <div><dt>Nodes</dt><dd>{nodes.length}</dd></div>
                  <div><dt>Edges</dt><dd>{edges.length}</dd></div>
                </dl>
              </>
            ) : <p className="muted">No workflow selected.</p>}
          </div>
        </section>
      </main>
    </div>
  );
}

export default App;
