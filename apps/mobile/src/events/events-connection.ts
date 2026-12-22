import { parseHubEvent, type HubEvent } from '@tsynapse/api';

const readyTimeout = 10_000;
const firstDelay = 1_000;
const longestDelay = 30_000;

export type EventsStatus = 'stopped' | 'connecting' | 'open' | 'waiting';

type Handlers = {
  readonly onEvent: (event: HubEvent) => void;
  readonly onReady: (ready: { readonly resumed: boolean }) => void;
};

export type EventsConnection = {
  readonly start: () => void;
  readonly stop: () => void;
  readonly retryNow: () => void;
  readonly reconnect: () => void;
  readonly getStatus: () => EventsStatus;
  readonly subscribe: (listener: () => void) => () => void;
};

function retryDelay(failures: number): number {
  const delay = Math.min(longestDelay, firstDelay * 2 ** (failures - 1));
  return delay * (0.5 + Math.random() / 2);
}

export function createEventsConnection(url: string, handlers: Handlers): EventsConnection {
  const listeners = new Set<() => void>();
  let status: EventsStatus = 'stopped';
  let socket: WebSocket | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let attempts = 0;
  let failures = 0;

  function setStatus(next: EventsStatus) {
    if (status === next) return;
    status = next;
    for (const listener of listeners) listener();
  }

  function release() {
    clearTimeout(timer);
    const released = socket;
    socket = undefined;
    released?.close();
  }

  function lose() {
    release();
    failures += 1;
    setStatus('waiting');
    timer = setTimeout(open, retryDelay(failures));
  }

  function open() {
    release();
    attempts += 1;
    setStatus('connecting');
    let opened: WebSocket;
    try {
      opened = new WebSocket(url);
    } catch {
      lose();
      return;
    }
    socket = opened;
    const loseThis = () => {
      if (socket === opened) lose();
    };
    timer = setTimeout(loseThis, readyTimeout);
    opened.onclose = loseThis;
    opened.onerror = loseThis;
    opened.onmessage = ({ data }: MessageEvent<unknown>) => {
      if (socket !== opened || typeof data !== 'string') return;
      const event = parseHubEvent(data);
      if (event?.type === 'ready') {
        clearTimeout(timer);
        failures = 0;
        setStatus('open');
        handlers.onReady({ resumed: attempts > 1 });
      } else if (event) {
        handlers.onEvent(event);
      }
    };
  }

  return {
    start: () => {
      if (status === 'stopped') open();
    },
    stop: () => {
      release();
      setStatus('stopped');
    },
    retryNow: () => {
      if (status === 'waiting') open();
    },
    reconnect: () => {
      if (status !== 'stopped') open();
    },
    getStatus: () => status,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
