import type { Span } from '../lib/types';
import type { TokenView } from '../lib/view';

interface Props {
  tokens: TokenView[];
  active: number;
  onHover: (span: Span | null) => void;
}

export function TokensView({ tokens, active, onHover }: Props) {
  return (
    <ol className="tokens" aria-label="Token stream" onMouseLeave={() => onHover(null)}>
      {tokens.map((t, i) => (
        <li
          key={i}
          className={`token cat-${t.category}${i === active ? ' is-active' : ''}`}
          onMouseEnter={() => onHover(t.span)}
          onFocus={() => onHover(t.span)}
          onBlur={() => onHover(null)}
          tabIndex={0}
        >
          <span className="token-type">{t.type}</span>
          <span className="token-literal">{t.category === 'eof' ? 'end of input' : JSON.stringify(t.literal)}</span>
          <span className="token-pos">
            {t.line}:{t.col}
          </span>
        </li>
      ))}
    </ol>
  );
}
