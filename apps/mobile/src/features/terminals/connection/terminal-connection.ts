import { triedAgainLater } from '@/hub/let-pass';
import { retryDelay } from '@/hub/retry-delay';
import { openSocket } from '@/hub/traffic';

import type { Bytes } from './bytes';
import { createInputQueue } from './input-queue';
import { parseNotice, type Replay } from './notices';

const readyTimeout = 10_000;
const quietLimit = 75_000;
const staleAfter = 35_000;
const redrawDelay = 150;
const largestSide = 1000;

const invalidMessage = 1008;
const openedElsewhere = 4001;
const terminalGone = 4004;
const needsPhoneReason = 'needs-phone';

export type TerminalSize = { readonly columns: number; readonly rows: number };

export type ConnectionState =
  | {
      readonly kind:
        | 'idle'
        | 'connecting'
        | 'open'
        | 'away'
        | 'waiting'
        | 'replaced'
        | 'gone'
        | 'refused'
        | 'locked';
      readonly exitCode?: never;
    }
  | { readonly kind: 'exited'; readonly exitCode: number };

export const isConnected = ({ kind }: ConnectionState) => kind === 'open' || kind === 'away';

export const isLive = (state: ConnectionState) =>
  isConnected(state) || state.kind === 'connecting' || state.kind === 'waiting';

const isHeldBack = ({ kind }: ConnectionState) =>
  kind === 'replaced' || kind === 'refused' || kind === 'locked';

export type StreamAddress = (options: { readonly takeover: boolean }) => string;

type Handlers = {
  readonly onReplay: (stream: number, replay: Replay) => void;
  readonly onOutput: (stream: number, bytes: Uint8Array) => void;
  readonly stillExists: () => Promise<boolean>;
};

export type TerminalConnection = {
  readonly start: (size: TerminalSize, options?: { readonly takeover: boolean }) => void;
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

function clampSide(side: number): number {
  return Math.max(1, Math.min(largestSide, Math.floor(side)));
}

function clamp({ columns, rows }: TerminalSize): TerminalSize {
  return { columns: clampSide(columns), rows: clampSide(rows) };
}

export function createTerminalConnection(
  addressOf: StreamAddress,
  handlers: Handlers,
): TerminalConnection {
  const listeners = new Set<() => void>();
  let state: ConnectionState = { kind: 'idle' };
  let socket: WebSocket | undefined;
  let stream = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let redraw: ReturnType<typeof setTimeout> | undefined;
  let failures = 0;
  let heardAt = 0;
  let active = true;
  let takeover = true;
  let size: TerminalSize = { columns: 80, rows: 24 };

  const input = createInputQueue((part) => socket?.send(part));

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
    input.clear();
    released?.close();
  }

  function finish(end: ConnectionState) {
    release();
    become(end);
  }

  function lookFor(attempt: number) {
    handlers.stillExists().then((exists) => {
      if (!exists && attempt === stream && state.kind === 'waiting') finish({ kind: 'gone' });
    }, triedAgainLater);
  }

  function lose() {
    const wasOpen = isConnected(state);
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

  function open(replay: Replay) {
    failures = 0;
    takeover = false;
    become({ kind: 'open' });
    handlers.onReplay(stream, replay);
    if (replay.complete) tell(size);
    else askForRedraw();
  }

  function follow(isAway: boolean) {
    if (!isConnected(state)) return;
    if (isAway) input.drop();
    become({ kind: isAway ? 'away' : 'open' });
  }

  function receiveText(text: string) {
    const notice = parseNotice(text);
    if (notice?.kind === 'exit') finish({ kind: 'exited', exitCode: notice.exitCode });
    else if (notice?.kind === 'input') input.allow(notice.room);
    else if (notice?.kind === 'computer') follow(notice.isAway);
    else if (notice) open(notice.replay);
  }

  function end(code: number | undefined, reason: string | undefined) {
    if (code === openedElsewhere) finish({ kind: 'replaced' });
    else if (code === terminalGone) finish({ kind: 'gone' });
    else if (code === invalidMessage) {
      finish({ kind: reason === needsPhoneReason ? 'locked' : 'refused' });
    } else lose();
  }

  function connect() {
    release();
    stream += 1;
    become({ kind: 'connecting' });
    let opened: WebSocket;
    try {
      opened = openSocket(addressOf({ takeover }));
    } catch {
      lose();
      return;
    }
    socket = opened;
    opened.binaryType = 'arraybuffer';
    timer = setTimeout(lose, readyTimeout);
    opened.onclose = ({ code, reason }) => {
      if (socket === opened) end(code, reason);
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
    start: (first, options) => {
      size = clamp(first);
      if (state.kind === 'idle') takeover = options?.takeover ?? true;
      if (state.kind === 'idle' || isLive(state)) connect();
    },
    stop: () => {
      stream += 1;
      finish({ kind: 'idle' });
    },
    refresh: () => {
      if (active && isLive(state)) connect();
    },
    setActive: (next) => {
      if (active === next) return;
      active = next;
      if (!active) takeover = false;
      if (!isLive(state)) return;
      if (active) connect();
      else if (!isConnected(state)) lose();
    },
    checkNow: () => {
      if (active && state.kind === 'waiting') connect();
      if (isConnected(state) && Date.now() - heardAt >= staleAfter) connect();
    },
    interrupt: () => {
      if (state.kind === 'connecting' || isConnected(state)) lose();
    },
    takeBack: () => {
      if (!isLive(state) && !isHeldBack(state)) return;
      takeover = true;
      connect();
    },
    send: (bytes) => {
      if (state.kind !== 'open') return false;
      input.add(bytes);
      return true;
    },
    resize: (next) => {
      const { columns, rows } = clamp(next);
      if (columns === size.columns && rows === size.rows) return;
      size = { columns, rows };
      clearTimeout(redraw);
      if (isConnected(state)) tell(size);
    },
    acknowledge: (shown, count) => {
      if (shown === stream && isConnected(state) && count > 0) tell({ acknowledged: count });
    },
    getState: () => state,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
