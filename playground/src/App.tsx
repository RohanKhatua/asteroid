import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AstView } from './components/AstView';
import { Editor } from './components/Editor';
import { ErrorsView } from './components/ErrorsView';
import { TokensView } from './components/TokensView';
import { Inspector, TIMEOUT_MS, type RunOutcome } from './lib/client';
import { defaultExample, examples } from './lib/examples';
import { decodeHash, encodeHash } from './lib/share';
import type { Span } from './lib/types';
import { tokenAt, toView, type ResultView } from './lib/view';

type Tab = 'tokens' | 'ast' | 'errors';
type Status = { kind: 'loading' } | { kind: 'ok'; ms: number } | { kind: 'error'; message: string } | { kind: 'timeout' };

const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform);
const runKeys = isMac ? '⌘ Enter' : 'Ctrl Enter';

export function App() {
  const [source, setSource] = useState(defaultExample.source);
  const [exampleId, setExampleId] = useState(defaultExample.id);
  const [view, setView] = useState<ResultView | null>(null);
  const [ranSource, setRanSource] = useState('');
  const [status, setStatus] = useState<Status>({ kind: 'loading' });
  const [tab, setTab] = useState<Tab>('ast');
  const [hover, setHover] = useState<Span | null>(null);
  const [cursor, setCursor] = useState(0);
  const [shared, setShared] = useState(false);

  const inspector = useRef<Inspector | null>(null);
  const latest = useRef(0);
  const sourceRef = useRef(source);
  sourceRef.current = source;

  const run = useCallback(async (code: string) => {
    const ticket = ++latest.current;
    const outcome: RunOutcome = await inspector.current!.run(code);
    if (ticket !== latest.current) return; // a newer run started meanwhile
    if (outcome.kind === 'ok') {
      setView(toView(code, outcome.result));
      setRanSource(code);
      setStatus({ kind: 'ok', ms: outcome.ms });
    } else if (outcome.kind === 'timeout') {
      setStatus({ kind: 'timeout' });
    } else {
      setStatus({ kind: 'error', message: outcome.message });
    }
  }, []);

  // Start the worker, load a shared program from the URL, and run it.
  useEffect(() => {
    inspector.current = new Inspector();
    let cancelled = false;
    void (async () => {
      const fromHash = await decodeHash(location.hash);
      if (cancelled) return;
      const code = fromHash ?? sourceRef.current;
      if (fromHash !== null) {
        setSource(fromHash);
        setExampleId('');
      }
      void run(code);
    })();
    return () => {
      cancelled = true;
      inspector.current?.dispose();
    };
  }, [run]);

  // Re-inspect shortly after typing stops; Run / ⌘↵ does it at once.
  useEffect(() => {
    if (source === ranSource) return;
    const t = setTimeout(() => void run(source), 300);
    return () => clearTimeout(t);
  }, [source, ranSource, run]);

  const onChange = useCallback((code: string) => {
    setSource(code);
    setShared(false);
  }, []);

  const pickExample = (id: string) => {
    const ex = examples.find((e) => e.id === id);
    if (!ex) return;
    setExampleId(id);
    setSource(ex.source);
    setShared(false);
    history.replaceState(null, '', location.pathname);
    void run(ex.source);
  };

  const share = async () => {
    const hash = await encodeHash(source);
    history.replaceState(null, '', hash);
    try {
      await navigator.clipboard.writeText(location.href);
    } catch {
      // the link is in the address bar either way
    }
    setShared(true);
  };

  const fresh = view !== null && ranSource === source;
  const activeToken = view && fresh ? tokenAt(view.tokens, cursor) : -1;
  const illegalTokens = useMemo(() => view?.tokens.filter((t) => t.category === 'illegal') ?? [], [view]);
  const problems = (view?.errors.length ?? 0) + illegalTokens.length;
  const example = examples.find((e) => e.id === exampleId);

  return (
    <div className="page">
      <header className="masthead">
        <div className="title-row">
          <h1>
            <span className="mark" aria-hidden>
              ✱
            </span>{' '}
            Asteroid Playground
          </h1>
          <nav className="links">
            <a href="https://github.com/RohanKhatua/asteroid">Source</a>
            <a href="https://rohankhatua.dev">rohankhatua.dev</a>
          </nav>
        </div>
        <p className="lede">
          Asteroid is a Monkey-style language from Thorsten Ball’s <cite>Writing an Interpreter in Go</cite>. Its Go
          lexer and parser run here as WebAssembly, in a Web Worker: type, and watch your code become tokens and a
          syntax tree.
        </p>
        <Pipeline view={fresh ? view : null} />
      </header>

      <main className="workbench">
        <section className="pane pane-editor" aria-label="Editor">
          <div className="toolbar">
            <label className="select">
              <span className="sr-only">Example program</span>
              <select value={exampleId} onChange={(e) => pickExample(e.target.value)}>
                {exampleId === '' && <option value="">Your program</option>}
                {examples.map((e) => (
                  <option key={e.id} value={e.id}>
                    {e.title}
                  </option>
                ))}
              </select>
            </label>
            <div className="toolbar-actions">
              <button type="button" className="btn" onClick={() => void share()}>
                {shared ? 'Link copied' : 'Share'}
              </button>
              <button type="button" className="btn btn-primary" onClick={() => void run(source)}>
                Run <kbd>{runKeys}</kbd>
              </button>
            </div>
          </div>
          {example && <p className="blurb">{example.blurb}</p>}
          <Editor
            value={source}
            onChange={onChange}
            onRun={() => void run(sourceRef.current)}
            onCursor={setCursor}
            highlight={hover}
            illegalSpans={fresh ? view.illegal : []}
          />
          <StatusLine status={status} stale={!fresh && status.kind === 'ok'} />
        </section>

        <section className="pane pane-inspector" aria-label="Inspector">
          <div className="tabs" role="tablist">
            <TabButton id="tokens" tab={tab} setTab={setTab} label="Tokens" count={view?.tokens.length} />
            <TabButton id="ast" tab={tab} setTab={setTab} label="AST" count={view?.program.children.length} />
            <TabButton id="errors" tab={tab} setTab={setTab} label="Errors" count={problems} alert={problems > 0} />
          </div>
          <div className="tab-body" role="tabpanel" aria-label={tab}>
            {!view ? (
              <p className="empty">Loading the interpreter…</p>
            ) : tab === 'tokens' ? (
              <TokensView tokens={view.tokens} active={activeToken} onHover={setHover} />
            ) : tab === 'ast' ? (
              <AstView program={view.program} onHover={setHover} />
            ) : (
              <ErrorsView errors={view.errors} illegal={illegalTokens} onHover={setHover} />
            )}
          </div>
        </section>
      </main>

      <footer className="foot">
        <p>
          Hover a token or a tree node to see its source. The evaluator is the book’s next chapter and isn’t built yet,
          so programs are lexed and parsed, not run. Share links keep the program in the URL; nothing is sent to a
          server.
        </p>
      </footer>
    </div>
  );
}

function Pipeline({ view }: { view: ResultView | null }) {
  const stages = [
    { name: 'Lexer', detail: view ? `${view.tokens.length} tokens` : '…', state: 'done' },
    {
      name: 'Parser',
      detail: view ? `${view.statements} statements${view.errors.length ? `, ${view.errors.length} errors` : ''}` : '…',
      state: 'done',
    },
    { name: 'Evaluator', detail: 'not built yet', state: 'todo' },
  ];
  return (
    <ol className="pipeline" aria-label="Interpreter stages">
      <li className="stage stage-source">
        <span className="stage-name">Source</span>
      </li>
      {stages.map((s) => (
        <li key={s.name} className={`stage stage-${s.state}`}>
          <span className="stage-name">{s.name}</span>
          <span className="stage-detail">{s.detail}</span>
        </li>
      ))}
    </ol>
  );
}

function TabButton(props: {
  id: Tab;
  tab: Tab;
  setTab: (t: Tab) => void;
  label: string;
  count?: number;
  alert?: boolean;
}) {
  const selected = props.tab === props.id;
  return (
    <button
      type="button"
      role="tab"
      aria-selected={selected}
      className={`tab${selected ? ' is-selected' : ''}`}
      onClick={() => props.setTab(props.id)}
    >
      {props.label}
      {props.count !== undefined && <span className={`count${props.alert ? ' alert' : ''}`}>{props.count}</span>}
    </button>
  );
}

function StatusLine({ status, stale }: { status: Status; stale: boolean }) {
  let text: string;
  let cls = 'status';
  switch (status.kind) {
    case 'loading':
      text = 'Loading the interpreter (WebAssembly)…';
      break;
    case 'ok':
      text = stale ? 'Editing…' : `Lexed and parsed in ${status.ms < 1 ? '<1' : status.ms.toFixed(1)} ms`;
      cls += ' ok';
      break;
    case 'timeout':
      text = `Stopped after ${TIMEOUT_MS / 1000} s: the interpreter didn’t finish, so its worker was restarted.`;
      cls += ' bad';
      break;
    case 'error':
      text = status.message;
      cls += ' bad';
      break;
  }
  return (
    <p className={cls} role="status">
      {text}
    </p>
  );
}
