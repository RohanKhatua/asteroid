// Talks to the inspector worker. Each run gets a deadline; if the worker
// misses it, it's terminated and a fresh one is started for the next run.

import type { Ready, Request, Response } from '../worker/inspector.worker';
import type { InspectResult } from './types';

export const TIMEOUT_MS = 2000;

export type RunOutcome =
  | { kind: 'ok'; result: InspectResult; ms: number }
  | { kind: 'error'; message: string }
  | { kind: 'timeout' };

export class Inspector {
  private worker!: Worker;
  private ready!: Promise<void>;
  private nextId = 1;
  private pending = new Map<number, (r: RunOutcome) => void>();

  constructor() {
    this.start();
  }

  private start() {
    this.worker = new Worker(new URL('../worker/inspector.worker.ts', import.meta.url), { type: 'module' });
    this.ready = new Promise((resolve, reject) => {
      this.worker.addEventListener('message', (e: MessageEvent<Ready | Response>) => {
        const msg = e.data;
        if ('ready' in msg) {
          if (msg.ready) resolve();
          else reject(new Error(msg.error));
          return;
        }
        const done = this.pending.get(msg.id);
        if (!done) return;
        this.pending.delete(msg.id);
        if (!msg.ok && msg.dead) this.restart();
        done(msg.ok ? { kind: 'ok', result: msg.result, ms: msg.ms } : { kind: 'error', message: msg.error });
      });
      this.worker.addEventListener('error', (e) => reject(new Error(e.message || 'the inspector worker failed to start')));
    });
    this.ready.catch(() => {}); // surfaced by run()
  }

  /** Runs a program; with evaluate false it is only lexed and parsed. */
  async run(source: string, evaluate = true): Promise<RunOutcome> {
    try {
      await this.ready; // loading the wasm doesn't count against the run's deadline
    } catch (e) {
      return { kind: 'error', message: `Could not load the interpreter: ${(e as Error).message}` };
    }
    const id = this.nextId++;
    return new Promise((resolve) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        this.restart();
        resolve({ kind: 'timeout' });
      }, TIMEOUT_MS);
      this.pending.set(id, (r) => {
        clearTimeout(timer);
        resolve(r);
      });
      this.worker.postMessage({ id, source, evaluate } satisfies Request);
    });
  }

  /** Kills the worker (a stuck run dies with it) and starts a fresh one. */
  private restart() {
    this.worker.terminate();
    for (const done of this.pending.values()) done({ kind: 'timeout' });
    this.pending.clear();
    this.start();
  }

  dispose() {
    this.worker.terminate();
  }
}
