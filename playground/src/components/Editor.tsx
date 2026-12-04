import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
import { bracketMatching, indentOnInput } from '@codemirror/language';
import { EditorState, StateEffect, StateField, type Extension } from '@codemirror/state';
import {
  Decoration,
  EditorView,
  drawSelection,
  highlightActiveLine,
  keymap,
  lineNumbers,
  type DecorationSet,
} from '@codemirror/view';
import { useEffect, useRef } from 'react';
import { asteroidHighlight, asteroidLanguage } from '../lib/language';
import type { Span } from '../lib/types';

// One decoration field per kind of mark: the span you're hovering in the
// inspector, and ILLEGAL tokens from the last run.
function markField(className: string) {
  const set = StateEffect.define<Span[]>();
  const mark = Decoration.mark({ class: className });
  const field = StateField.define<DecorationSet>({
    create: () => Decoration.none,
    update(deco, tr) {
      deco = deco.map(tr.changes);
      for (const e of tr.effects) {
        if (e.is(set)) {
          const len = tr.state.doc.length;
          deco = Decoration.set(
            e.value
              .map(({ from, to }) => ({ from: Math.min(from, len), to: Math.min(to, len) }))
              .filter(({ from, to }) => to > from)
              .map(({ from, to }) => mark.range(from, to)),
            true,
          );
        }
      }
      return deco;
    },
    provide: (f) => EditorView.decorations.from(f),
  });
  return { set, field };
}

const hover = markField('cm-hover-span');
const illegal = markField('cm-illegal');

interface Props {
  value: string;
  onChange: (value: string) => void;
  onRun: () => void;
  onCursor: (offset: number) => void;
  highlight: Span | null;
  illegalSpans: Span[];
}

export function Editor({ value, onChange, onRun, onCursor, highlight, illegalSpans }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  // Keep the latest callbacks without rebuilding the editor.
  const cb = useRef({ onChange, onRun, onCursor });
  cb.current = { onChange, onRun, onCursor };

  useEffect(() => {
    const extensions: Extension[] = [
      lineNumbers(),
      history(),
      drawSelection(),
      indentOnInput(),
      bracketMatching(),
      highlightActiveLine(),
      asteroidLanguage,
      asteroidHighlight,
      hover.field,
      illegal.field,
      keymap.of([
        { key: 'Mod-Enter', run: () => (cb.current.onRun(), true), preventDefault: true },
        indentWithTab,
        ...defaultKeymap,
        ...historyKeymap,
      ]),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) cb.current.onChange(u.state.doc.toString());
        if (u.selectionSet || u.docChanged) cb.current.onCursor(u.state.selection.main.head);
      }),
      EditorView.contentAttributes.of({ 'aria-label': 'Asteroid source code' }),
    ];
    const v = new EditorView({
      state: EditorState.create({ doc: value, extensions }),
      parent: host.current!,
    });
    view.current = v;
    return () => v.destroy();
    // The editor is created once; `value` changes are pushed in below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Replace the document when it changes from outside (examples, share links).
  useEffect(() => {
    const v = view.current;
    if (v && v.state.doc.toString() !== value) {
      v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: value } });
    }
  }, [value]);

  useEffect(() => {
    view.current?.dispatch({ effects: hover.set.of(highlight ? [highlight] : []) });
  }, [highlight]);

  useEffect(() => {
    view.current?.dispatch({ effects: illegal.set.of(illegalSpans) });
  }, [illegalSpans]);

  return <div className="editor" ref={host} />;
}
