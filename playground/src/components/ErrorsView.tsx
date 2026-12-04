import type { Span } from '../lib/types';
import type { TokenView } from '../lib/view';

interface Props {
  errors: string[];
  illegal: TokenView[];
  onHover: (span: Span | null) => void;
}

export function ErrorsView({ errors, illegal, onHover }: Props) {
  if (errors.length === 0 && illegal.length === 0) {
    return <p className="empty ok">No parser errors and no illegal characters.</p>;
  }
  return (
    <div className="problems">
      {errors.length > 0 && (
        <section>
          <h3>Parser</h3>
          <ul>
            {errors.map((e, i) => (
              <li key={i} className="problem">
                {e}
              </li>
            ))}
          </ul>
        </section>
      )}
      {illegal.length > 0 && (
        <section>
          <h3>Lexer</h3>
          <ul onMouseLeave={() => onHover(null)}>
            {illegal.map((t, i) => (
              <li key={i} className="problem" onMouseEnter={() => onHover(t.span)}>
                ILLEGAL character <code>{JSON.stringify(t.literal)}</code> at {t.line}:{t.col}
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
