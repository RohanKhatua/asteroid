import { TIMEOUT_MS } from '../lib/client';
import type { Span } from '../lib/types';
import type { ResultView as Result } from '../lib/view';

interface Props {
  view: Result;
  onHover: (span: Span | null) => void;
  onShowErrors: () => void;
}

export function ResultPanel({ view, onHover, onShowErrors }: Props) {
  const ev = view.eval;
  if (view.timedOut) {
    return (
      <div className="result">
        <div className="problem runtime">
          Stopped after {TIMEOUT_MS / 1000} s. The program was still running, so the Web Worker running the interpreter
          was terminated and a fresh one started. The page never froze.
        </div>
      </div>
    );
  }
  if (!ev) {
    return (
      <div className="result">
        <p className="empty">
          Not run: the parser found {view.errors.length === 1 ? 'an error' : `${view.errors.length} errors`}.{' '}
          <button type="button" className="linkish" onClick={onShowErrors}>
            See errors
          </button>
        </p>
      </div>
    );
  }
  return (
    <div className="result">
      <section>
        <h3>Output</h3>
        {ev.output ? (
          <pre className="output">
            {ev.output}
            {ev.truncated && <span className="truncated">… output cut off at 64 KB</span>}
          </pre>
        ) : (
          <p className="empty small">Nothing printed. Call puts(…) to print.</p>
        )}
      </section>
      <section>
        <h3>{ev.error ? 'Error' : 'Value'}</h3>
        {ev.error ? (
          <div
            className="problem runtime"
            onMouseEnter={() => onHover(ev.error!.span)}
            onMouseLeave={() => onHover(null)}
            tabIndex={0}
          >
            <span className="problem-where">{ev.error.where}</span> {ev.error.message}
          </div>
        ) : ev.type ? (
          <div className="value">
            <span className="value-type">{ev.type}</span>
            <pre>{ev.value}</pre>
          </div>
        ) : (
          <p className="empty small">The last statement has no value (it’s a let).</p>
        )}
      </section>
    </div>
  );
}
