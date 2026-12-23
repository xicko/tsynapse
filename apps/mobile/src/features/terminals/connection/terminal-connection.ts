import type { Bytes } from './bytes';
import { parseNotice, type Replay } from './notices';

const readyTimeout = 10_000;
const quietLimit = 75_000;
const staleAfter = 35_000;
const firstDelay = 1_000;
const longestDelay = 30_000;
const redrawDelay = 150;
const largestMessage = 64 * 1024;
const largestSide = 1000;

const invalidMessage = 1008;
const openedElsewhere = 4001;
const terminalGone = 4004;

export type TerminalSize = { readonly columns: number; readonly rows: number };

export type ConnectionState =
  | {
      readonly kind: 'idle' | 'connecting' | 'open' | 'waiting' | 'replaced' | 'gone' | 'refused';
      readonly exitCode?: never;
    }
  | { readonly kind: 'exited'; readonly exitCode: number };

type Handlers = {
  readonly onReplay: (stream: number, replay: Replay) => void;
  readonly onOutput: (stream: number, bytes: Uint8Array) => void;
  readonly stillExists: () => Promise<boolean>;
};

export type TerminalConnection = {
  readonly start: (size: TerminalSize) => void;
  readonly stop: () => void;
  readonly refresh: () => void;
  readonly setActive: (active: boolean) => void;
  readonly checkNow: () => void;
  readonly interrupt: () => void;
  readonly takeBack: () => void;
  readonly send: (bytes: Bytes) => boolean;
  readonly resize: (size: TerminalSize) => void;
  readonly acknowledge: (stream: number, count: number) => void;
  readonly getState: () => ConnectionState;
  readonly subscribe: (listener: () => void) => () => void;
};

function retryDelay(failures: number): number {
  const delay = Math.min(longestDelay, firstDelay * 2 ** (failures - 1));
  return delay * (0.5 + Math.random() / 2);
}

function clampSide(side: number): number {
  return Math.max(1, Math.min(largestSide, Math.floor(side)));
}

function clamp({ columns, rows }: TerminalSize): TerminalSize {
  return { columns: clampSide(columns), rows: clampSide(rows) };
}

export function createTerminalConnection(url: string, handlers: Handlers): TerminalConnection {
  const listeners = new Set<() => void>();
  let state: ConnectionState = { kind: 'idle' };
  let socket: WebSocket | undefined;
  let stream = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let redraw: ReturnType<typeof setTimeout> | undefined;
  let failures = 0;
  let heardAt = 0;
  let active = true;
  let size: TerminalSize = { columns: 80, rows: 24 };

  const isLive = () => ['connecting', 'open', 'waiting'].includes(state.kind);

  function become(next: ConnectionState) {
    if (state.kind === next.kind) return;
    state = next;
    for (const listener of listeners) listener();
  }

  function release() {
    clearTimeout(timer);
    clearTimeout(redraw);
    const released = socket;
    socket = undefined;
    released?.close();
  }

  function finish(end: ConnectionState) {
    release();
    become(end);
  }

  function lookFor(attempt: number) {
    handlers.stillExists().then(
      (exists) => {
        if (!exists && attempt === stream && state.kind === 'waiting') finish({ kind: 'gone' });
      },
      () => undefined,
    );
  }

  function lose() {
    const wasOpen = state.kind === 'open';
    release();
    become({ kind: 'waiting' });
    if (!active) return;
    failures += 1;
    timer = setTimeout(connect, retryDelay(failures));
    if (!wasOpen) lookFor(stream);
  }

  function tell(message: object) {
    socket?.send(JSON.stringify(message));
  }

  function askForRedraw() {
    const { columns, rows } = size;
    tell({ columns, rows: rows > 1 ? rows - 1 : rows + 1 });
    redraw = setTimeout(() => tell(size), redrawDelay);
  }

  function hear() {
    heardAt = Date.now();
    clearTimeout(timer);
    timer = setTimeout(() => (active ? connect() : lose()), quietLimit);
  }

  function receiveText(text: string) {
    const notice = parseNotice(text);
    if (notice?.exitCode !== undefined) {
      finish({ kind: 'exited', exitCode: notice.exitCode });
    } else if (notice) {
      failures = 0;
      become({ kind: 'open' });
      handlers.onReplay(stream, notice.replay);
      if (notice.replay.complete) tell(size);
      else askForRedraw();
    }
  }

  function end(code: number | undefined) {
    if (code === openedElsewhere) finish({ kind: 'replaced' });
    else if (code === terminalGone) finish({ kind: 'gone' });
    else if (code === invalidMessage) finish({ kind: 'refused' });
    else lose();
  }

  function connect() {
    release();
    stream += 1;
    become({ kind: 'connecting' });
    let opened: WebSocket;
    try {
      opened = new WebSocket(url);
    } catch {
      lose();
      return;
    }
    socket = opened;
    opened.binaryType = 'arraybuffer';
    timer = setTimeout(lose, readyTimeout);
    opened.onclose = ({ code }) => {
      if (socket === opened) end(code);
    };
    opened.onmessage = ({ data }: MessageEvent<unknown>) => {
      if (socket !== opened) return;
      hear();
      if (typeof data === 'string') receiveText(data);
      else if (data instanceof ArrayBuffer && data.byteLength > 0) {
        handlers.onOutput(stream, new Uint8Array(data));
      }
    };
  }

  return {
    start: (first) => {
      size = clamp(first);
      if (state.kind === 'idle' || isLive()) connect();
    },
    stop: () => {
      stream += 1;
      finish({ kind: 'idle' });
    },
    refresh: () => {
      if (active && isLive()) connect();
    },
    setActive: (next) => {
      if (active === next) return;
      active = next;
      if (!isLive()) return;
      if (active) connect();
      else if (state.kind !== 'open') lose();
    },
    checkNow: () => {
      if (active && state.kind === 'waiting') connect();
      if (state.kind === 'open' && Date.now() - heardAt >= staleAfter) connect();
    },
    interrupt: () => {
      if (state.kind === 'connecting' || state.kind === 'open') lose();
    },
    takeBack: () => {
      if (isLive() || state.kind === 'replaced' || state.kind === 'refused') connect();
    },
    send: (bytes) => {
      if (state.kind !== 'open') return false;
      for (let start = 0; start < bytes.length; start += largestMessage) {
        socket?.send(bytes.slice(start, start + largestMessage));
      }
      return true;
    },
    resize: (next) => {
      const { columns, rows } = clamp(next);
      if (columns === size.columns && rows === size.rows) return;
      size = { columns, rows };
      clearTimeout(redraw);
      if (state.kind === 'open') tell(size);
    },
    acknowledge: (shown, count) => {
      if (shown === stream && state.kind === 'open' && count > 0) tell({ acknowledged: count });
    },
    getState: () => state,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
