import { parseHubEvent, type HubEvent } from '@tsynapse/api';

import { retryDelay } from '@/hub/retry-delay';
import { openSocket } from '@/hub/traffic';

const readyTimeout = 10_000;
const usualHeartbeat = 30;
const missedHeartbeats = 2;

export type EventsStatus = 'stopped' | 'connecting' | 'open' | 'waiting';

export type Ready = {
  readonly resumed: boolean;
  readonly release: string | undefined;
  readonly hubId: string | undefined;
};

type Handlers = {
  readonly onEvent: (event: HubEvent) => void;
  readonly onReady: (ready: Ready) => void;
  readonly onQuiet?: () => void;
};

export type EventsConnection = {
  readonly start: () => void;
  readonly stop: () => void;
  readonly checkNow: () => void;
  readonly interrupt: () => void;
  readonly reconnect: () => void;
  readonly getStatus: () => EventsStatus;
  readonly subscribe: (listener: () => void) => () => void;
};

export function createEventsConnection(
  addressOf: () => string,
  handlers: Handlers,
): EventsConnection {
  const listeners = new Set<() => void>();
  let status: EventsStatus = 'stopped';
  let socket: WebSocket | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let failures = 0;
  let resumed = false;
  let heardAt = 0;
  let quietLimit = usualHeartbeat * missedHeartbeats * 1_000;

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
    resumed = true;
    setStatus('waiting');
    timer = setTimeout(open, retryDelay(failures));
  }

  function open() {
    setStatus('connecting');
    connect();
  }

  function replaceWhenQuiet() {
    heardAt = Date.now();
    clearTimeout(timer);
    timer = setTimeout(() => {
      handlers.onQuiet?.();
      connect();
    }, quietLimit);
  }

  function connect() {
    release();
    let opened: WebSocket;
    try {
      opened = openSocket(addressOf());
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
      if (socket !== opened) return;
      const event = typeof data === 'string' ? parseHubEvent(data) : undefined;
      if (event?.type === 'ready') {
        const { heartbeatSeconds = usualHeartbeat } = event.data ?? {};
        quietLimit = heartbeatSeconds * missedHeartbeats * 1_000;
      }
      replaceWhenQuiet();
      if (event?.type === 'ready') {
        const ready = { resumed, release: event.data?.release, hubId: event.data?.hubId };
        failures = 0;
        resumed = false;
        setStatus('open');
        handlers.onReady(ready);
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
      resumed = true;
      setStatus('stopped');
    },
    checkNow: () => {
      if (status === 'waiting') open();
      if (status === 'open' && Date.now() - heardAt >= quietLimit) connect();
    },
    interrupt: () => {
      if (status === 'connecting' || status === 'open') lose();
    },
    reconnect: () => {
      if (status === 'stopped') return;
      resumed = true;
      open();
    },
    getStatus: () => status,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
