import { t } from '@lingui/core/macro';
import { shallow } from 'zustand/shallow';

import { retryDelay } from '@/hub/retry-delay';
import { openSocket } from '@/hub/traffic';

import { readPacket, type Packet } from './packets';
import { createPace, type Ladder, type Quality, type QualityChoice } from './quality';

const openTimeout = 12_000;
const quietLimit = 16_000;
const reviewInterval = 1_000;
const acknowledgeDelay = 30;
const acknowledgeAtOnce = 32 * 1024;
const longestRetryDelay = 10_000;

const invalidMessage = 1008;
const openedElsewhere = 4001;
const screenGone = 4004;

export type ConnectionState =
  | { readonly kind: 'idle' | 'opening' | 'live' | 'taken'; readonly error?: never }
  | { readonly kind: 'waiting' | 'failed'; readonly error: unknown };

export type OpenedScreen = { readonly id: string; readonly addressOf: () => string };

type Handlers = {
  readonly open: (quality: Quality, isDark: boolean) => Promise<OpenedScreen>;
  readonly close: (id: string) => void;
  readonly onPacket: (bytes: Uint8Array) => void;
  readonly mayPass: (error: unknown, wasLive: boolean, lostFor: number) => boolean;
  readonly read?: (bytes: Uint8Array) => Packet | undefined;
  readonly say?: (quality: Quality) => object;
  readonly ladder?: Ladder;
  readonly keepsScreen?: boolean;
  readonly now?: () => number;
};

type Notice = { readonly skipped?: boolean; readonly problem?: unknown };

export type ScreenConnection = ReturnType<typeof createScreenConnection>;

function readNotice(text: string): Notice {
  try {
    return (JSON.parse(text) ?? {}) as Notice;
  } catch {
    return {};
  }
}

export class LostScreen extends Error {
  readonly problem: unknown;
  readonly reason: string | undefined;

  constructor(problem?: unknown, reason?: string) {
    super(t`The connection to the phone was lost.`);
    this.name = 'LostScreen';
    this.problem = problem;
    this.reason = reason;
  }
}

export function createScreenConnection({
  open,
  close,
  onPacket,
  mayPass,
  read = readPacket,
  say = (quality) => quality,
  ladder,
  keepsScreen = false,
  now = Date.now,
}: Handlers) {
  const listeners = new Set<() => void>();
  const pace = createPace(now, ladder);
  let state: ConnectionState = { kind: 'idle' };
  let socket: WebSocket | undefined;
  let screen: OpenedScreen | undefined;
  let attempt = 0;
  let failures = 0;
  let isDark = false;
  let isOpen = false;
  let wasLive = false;
  let lostAt: number | undefined;
  let asked: Quality | undefined;
  let received = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let acknowledging: ReturnType<typeof setTimeout> | undefined;
  let reviewing: ReturnType<typeof setInterval> | undefined;

  function become(next: ConnectionState) {
    if (state.kind === next.kind && state.error === next.error) return;
    state = next;
    for (const listener of listeners) listener();
  }

  function tell(message: object) {
    if (isOpen) socket?.send(JSON.stringify(message));
  }

  function release() {
    clearTimeout(timer);
    clearTimeout(acknowledging);
    clearInterval(reviewing);
    acknowledging = undefined;
    received = 0;
    isOpen = false;
    const released = socket;
    socket = undefined;
    released?.close();
  }

  function forget() {
    if (screen) close(screen.id);
    screen = undefined;
  }

  function retry(error: unknown) {
    attempt += 1;
    release();
    failures += 1;
    lostAt ??= now();
    if (!mayPass(error, wasLive, now() - lostAt)) {
      forget();
      become({ kind: 'failed', error });
      return;
    }
    become({ kind: 'waiting', error });
    const delay = failures === 1 ? 0 : retryDelay(failures - 1, longestRetryDelay);
    timer = setTimeout(() => void connect(), delay);
  }

  function lose(error: unknown) {
    if (state.kind !== 'live' && !keepsScreen) forget();
    retry(error);
  }

  function acknowledge() {
    clearTimeout(acknowledging);
    acknowledging = undefined;
    if (received > 0) tell({ acknowledged: received });
    received = 0;
  }

  function hear() {
    clearTimeout(timer);
    timer = setTimeout(() => lose(new LostScreen()), quietLimit);
  }

  function follow() {
    const wanted = pace.review();
    if (shallow(wanted, asked)) return;
    asked = wanted;
    tell({ quality: say(wanted) });
  }

  function receive(bytes: Uint8Array) {
    received += bytes.length;
    if (received >= acknowledgeAtOnce) acknowledge();
    else acknowledging ??= setTimeout(acknowledge, acknowledgeDelay);
    const packet = read(bytes);
    if (packet?.kind === 'size') pace.restart();
    if (packet?.kind === 'picture') {
      if (!packet.isKey) pace.arrive(packet.time, bytes.length);
      failures = 0;
      lostAt = undefined;
      wasLive = true;
      become({ kind: 'live' });
    }
    onPacket(bytes);
  }

  function end(code: number | undefined, reason: string | undefined, problem: unknown) {
    if (code === openedElsewhere) {
      release();
      screen = undefined;
      become({ kind: 'taken' });
      return;
    }
    const isOver = code === screenGone || code === invalidMessage;
    if (isOver || problem !== undefined) screen = undefined;
    lose(new LostScreen(problem, isOver ? reason : undefined));
  }

  function join({ addressOf }: OpenedScreen) {
    const joined = openSocket(addressOf());
    let problem: unknown;
    socket = joined;
    joined.binaryType = 'arraybuffer';
    timer = setTimeout(() => {
      if (isOpen) pace.missFirst();
      lose(new LostScreen());
    }, openTimeout);
    reviewing = setInterval(follow, reviewInterval);
    pace.restart();
    joined.onopen = () => {
      if (socket === joined) isOpen = true;
    };
    joined.onclose = ({ code, reason }) => {
      if (socket === joined) end(code, reason, problem);
    };
    joined.onmessage = ({ data }: MessageEvent<unknown>) => {
      if (socket !== joined) return;
      if (state.kind === 'live') hear();
      if (typeof data === 'string') {
        const notice = readNotice(data);
        if (notice.skipped) pace.fault();
        problem = notice.problem ?? problem;
      } else if (data instanceof ArrayBuffer && data.byteLength > 0) {
        receive(new Uint8Array(data));
      }
    };
  }

  async function connect() {
    attempt += 1;
    const mine = attempt;
    release();
    if (state.kind !== 'waiting') become({ kind: 'opening' });
    try {
      if (!screen) {
        asked = pace.current();
        const opened = await open(asked, isDark);
        if (attempt !== mine) {
          close(opened.id);
          return;
        }
        screen = opened;
      }
      join(screen);
    } catch (error) {
      if (attempt === mine) retry(error);
    }
  }

  return {
    start: () => {
      if (state.kind === 'opening' || state.kind === 'live') return;
      failures = 0;
      lostAt = undefined;
      wasLive = false;
      become({ kind: 'opening' });
      void connect();
    },
    stop: () => {
      attempt += 1;
      release();
      forget();
      become({ kind: 'idle' });
    },
    resume: () => {
      if (state.kind === 'idle' || state.kind === 'waiting') void connect();
    },
    interrupt: () => {
      if (state.kind === 'live') retry(new LostScreen());
    },
    send: (bytes: Uint8Array<ArrayBuffer>) => {
      if (state.kind === 'live' && isOpen) socket?.send(bytes);
    },
    askAgain: () => tell({ again: true }),
    slowDown: pace.fault,
    fit: pace.fit,
    choose: (choice: QualityChoice) => {
      pace.choose(choice);
      if (state.kind === 'live') follow();
    },
    darken: (next: boolean) => {
      isDark = next;
      tell({ dark: next });
    },
    getState: () => state,
    subscribe: (listener: () => void) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
