import { parseLiveFrame, type LiveFrame } from './live-frames';

const openTimeout = 10_000;
const quietLimit = 75_000;
const staleAfter = 35_000;
const firstDelay = 1_000;
const longestDelay = 60_000;

const notShown = 4004;

type Handlers = {
  readonly onFrame: (frame: LiveFrame) => void;
  readonly onLost: () => void;
};

export type LiveConnection = {
  readonly start: () => void;
  readonly stop: () => void;
  readonly refresh: () => void;
  readonly checkNow: () => void;
  readonly interrupt: () => void;
};

type State = 'idle' | 'connecting' | 'open' | 'waiting' | 'unavailable';

function retryDelay(failures: number): number {
  const delay = Math.min(longestDelay, firstDelay * 2 ** (failures - 1));
  return delay * (0.5 + Math.random() / 2);
}

export function createLiveConnection(url: string, { onFrame, onLost }: Handlers): LiveConnection {
  let state: State = 'idle';
  let socket: WebSocket | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let failures = 0;
  let heardAt = 0;

  function release() {
    clearTimeout(timer);
    const released = socket;
    socket = undefined;
    released?.close();
    onLost();
  }

  function leaveFor(next: State) {
    release();
    state = next;
  }

  function lose() {
    leaveFor('waiting');
    failures += 1;
    timer = setTimeout(connect, retryDelay(failures));
  }

  function hear() {
    state = 'open';
    heardAt = Date.now();
    clearTimeout(timer);
    timer = setTimeout(connect, quietLimit);
  }

  function connect() {
    release();
    state = 'connecting';
    let opened: WebSocket;
    try {
      opened = new WebSocket(url);
    } catch {
      lose();
      return;
    }
    socket = opened;
    timer = setTimeout(lose, openTimeout);
    opened.onopen = () => {
      if (socket === opened) hear();
    };
    opened.onclose = ({ code }) => {
      if (socket !== opened) return;
      if (code === notShown) leaveFor('unavailable');
      else lose();
    };
    opened.onmessage = ({ data }: MessageEvent<unknown>) => {
      if (socket !== opened) return;
      failures = 0;
      hear();
      const frame = typeof data === 'string' ? parseLiveFrame(data) : undefined;
      if (frame) onFrame(frame);
    };
  }

  return {
    start: () => {
      if (state !== 'idle') return;
      failures = 0;
      connect();
    },
    stop: () => leaveFor('idle'),
    refresh: () => {
      if (state !== 'idle' && state !== 'unavailable') connect();
    },
    checkNow: () => {
      const isStale = state === 'open' && Date.now() - heardAt >= staleAfter;
      if (state === 'waiting' || isStale) connect();
    },
    interrupt: () => {
      if (state === 'connecting' || state === 'open') lose();
    },
  };
}
