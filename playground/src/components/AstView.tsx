import { useState } from 'react';
import type { Span } from '../lib/types';
import type { NodeView } from '../lib/view';

interface Props {
  program: NodeView;
  onHover: (span: Span | null) => void;
}

export function AstView({ program, onHover }: Props) {
  return (
    <div className="ast" onMouseLeave={() => onHover(null)}>
      <ul className="ast-root" role="tree" aria-label="Syntax tree">
        <AstNodeRow node={program} depth={0} onHover={onHover} />
      </ul>
      {program.children.length === 0 && <p className="empty">No statements yet. Try a let or return.</p>}
    </div>
  );
}

function AstNodeRow({ node, depth, onHover }: { node: NodeView; depth: number; onHover: Props['onHover'] }) {
  const [open, setOpen] = useState(true);
  const hasKids = node.children.length > 0;
  const label = node.kind === 'Skipped' || node.kind === 'Expression' ? truncate(node.value ?? '') : node.value;

  return (
    <li role="treeitem" aria-expanded={hasKids ? open : undefined} className={`ast-node kind-${node.kind}`}>
      <div
        className="ast-row"
        onMouseEnter={() => onHover(node.span)}
        onFocus={() => onHover(node.span)}
        onClick={() => hasKids && setOpen(!open)}
        onKeyDown={(e) => {
          if (hasKids && (e.key === 'Enter' || e.key === ' ')) {
            e.preventDefault();
            setOpen(!open);
          }
        }}
        tabIndex={0}
      >
        <span className="ast-caret" aria-hidden>
          {hasKids ? (open ? '▾' : '▸') : ''}
        </span>
        <span className="ast-kind">{node.kind}</span>
        {label && <code className="ast-value">{label}</code>}
        <span className="ast-where">{node.where}</span>
      </div>
      {node.note && <p className="ast-note">{node.note}</p>}
      {hasKids && open && (
        <ul role="group">
          {node.children.map((c, i) => (
            <AstNodeRow key={i} node={c} depth={depth + 1} onHover={onHover} />
          ))}
        </ul>
      )}
    </li>
  );
}

function truncate(s: string, max = 48): string {
  const one = s.replace(/\s+/g, ' ').trim();
  return one.length > max ? `${one.slice(0, max - 1)}…` : one;
}
