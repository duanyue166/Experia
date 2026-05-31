import { Handle, Position } from 'reactflow';

type WorkflowNodeCardProps = {
  id: string;
  data: {
    label?: string;
    typeName?: string;
    params?: Record<string, unknown>;
    inputs?: { id: string; name: string }[];
    outputs?: { id: string; name: string }[];
  };
  selected?: boolean;
};

export function WorkflowNodeCard({ id, data, selected }: WorkflowNodeCardProps) {
  return (
    <div className={`flow-node-card ${selected ? 'selected-node' : ''}`}>
      <div className="node-port-row">
        {(data.inputs ?? []).map((port) => (
          <Handle key={port.id} type="target" position={Position.Left} id={port.id} />
        ))}
      </div>
      <strong>{data.label}</strong>
      <span>{data.typeName}</span>
      <small>{JSON.stringify(data.params ?? {})}</small>
      <div className="node-port-row">
        {(data.outputs ?? []).map((port) => (
          <Handle key={port.id} type="source" position={Position.Right} id={port.id} />
        ))}
      </div>
    </div>
  );
}
