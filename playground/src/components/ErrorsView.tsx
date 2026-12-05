import type { Span } from '../lib/types';
import type { ProblemView, TokenView } from '../lib/view';

interface Props {
  errors: ProblemView[];
  runtime?: ProblemView;
  illegal: TokenView[];
  onHover: (span: Span | null) => void;
}

export function ErrorsView({ errors, runtime, illegal, onHover }: Props) {
  if (errors.length === 0 && illegal.length === 0 && !runtime) {
    return <p className="empty ok">No errors.</p>;
  }
  const section = (title: string, items: { key: string; text: string; where: string; span: Span }[]) =>
    items.length > 0 && (
      <section>
        <h3>{title}</h3>
        <ul onMouseLeave={() => onHover(null)}>
          {items.map((p) => (
            <li key={p.key} className="problem" onMouseEnter={() => onHover(p.span)} tabIndex={0} onFocus={() => onHover(p.span)}>
              <span className="problem-where">{p.where}</span> {p.text}
            </li>
          ))}
        </ul>
      </section>
    );
  return (
    <div className="problems">
      {section(
        'Parser',
        errors.map((e, i) => ({ key: `p${i}`, text: e.message, where: e.where, span: e.span })),
      )}
      {section(
        'Evaluator',
        runtime ? [{ key: 'r', text: runtime.message, where: runtime.where, span: runtime.span }] : [],
      )}
      {section(
        'Lexer',
        illegal.map((t, i) => ({
          key: `l${i}`,
          text: `illegal character ${JSON.stringify(t.literal)}`,
          where: `${t.line}:${t.col}`,
          span: t.span,
        })),
      )}
      {errors.length > 0 && <p className="hint">Programs with parse errors aren’t evaluated.</p>}
    </div>
  );
}
