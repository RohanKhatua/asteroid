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
      {program.children.length === 0 && <p className="empty">Nothing parsed yet.</p>}
    </div>
  );
}

// Below this depth nodes start collapsed, so big programs stay readable.
const OPEN_DEPTH = 4;

function AstNodeRow({ node, depth, onHover }: { node: NodeView; depth: number; onHover: Props['onHover'] }) {
  const [open, setOpen] = useState(depth < OPEN_DEPTH);
  const hasKids = node.children.length > 0;

  return (
    <li role="treeitem" aria-expanded={hasKids ? open : undefined} className="ast-node">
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
        {node.role && <span className="ast-role">{node.role}</span>}
        <span className={`ast-kind${node.kind.endsWith('Statement') ? ' is-statement' : ''}`}>{node.kind}</span>
        {node.value && <code className="ast-value">{node.value}</code>}
        <span className="ast-where">{node.where}</span>
      </div>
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
