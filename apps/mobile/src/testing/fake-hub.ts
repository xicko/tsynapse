import type { ErrorModel, HubEvent, paths } from '@tsynapse/api';
import { act, waitFor } from '@testing-library/react-native';

import { FakeSocket, lastSocket } from './fake-socket';
import { GuardWatch } from './guard-watch';
import { patternOf } from './path-pattern';
import { untilQuiet } from './turns';

type Method = 'get' | 'post' | 'put' | 'patch' | 'delete';
type Path = keyof paths;
type MethodOf<P extends Path> = {
  [M in Method]: paths[P][M] extends { responses: unknown } ? M : never;
}[Method];

type JsonOf<Response> = Response extends { content: { 'application/json': infer Body } }
  ? Body
  : undefined;
type SuccessOf<Operation> = Operation extends { responses: infer Responses }
  ? JsonOf<Responses[keyof Responses & (200 | 201 | 202 | 204)]>
  : never;

export type FakeRequest = {
  readonly method: string;
  readonly path: string;
  readonly query: Readonly<Record<string, string>>;
  readonly body: unknown;
};

export type ReceivedRequest = FakeRequest & {
  readonly headers: Headers;
  readonly bytes: Uint8Array<ArrayBuffer>;
};

type Respond = (request: ReceivedRequest) => Promise<Response> | Response;
type Route = { readonly method: string; readonly pattern: RegExp; readonly respond: Respond };
type PublishedEvent = { [E in HubEvent as E['type']]: Pick<E, 'type' | 'data'> }[HubEvent['type']];

const prefix = '/api/v1';
const heartbeat = 30_000;

export function json(status: number, body: unknown, type = 'application/json'): Response {
  if (body === undefined) return new Response(null, { status: 204 });
  return new Response(JSON.stringify(body), { status, headers: { 'content-type': type } });
}

export function problem(
  status: number,
  details: Partial<ErrorModel> = {},
  headers: Readonly<Record<string, string>> = {},
): Response {
  const response = json(
    status,
    { status, title: 'Failed', ...details },
    'application/problem+json',
  );
  for (const [name, value] of Object.entries(headers)) response.headers.set(name, value);
  return response;
}

function parse(bytes: Uint8Array): unknown {
  return JSON.parse(new TextDecoder().decode(bytes));
}

async function read(request: Request): Promise<ReceivedRequest> {
  const url = new URL(request.url);
  const bytes = new Uint8Array(await request.clone().arrayBuffer());
  const isJson = request.headers.get('content-type')?.includes('json') ?? false;
  return {
    method: request.method,
    path: url.pathname.slice(prefix.length),
    query: Object.fromEntries(url.searchParams),
    headers: request.headers,
    bytes,
    body: isJson && bytes.length > 0 ? parse(bytes) : undefined,
  };
}

function untilAborted(signal: AbortSignal | null | undefined): Promise<never> {
  return new Promise((_, reject) => {
    const abort = () => reject(new Error('fetch failed: Fetch request has been canceled'));
    if (signal?.aborted) abort();
    signal?.addEventListener('abort', abort);
  });
}

export class FakeHub {
  readonly url = 'http://hub.test:7420';
  readonly requests: FakeRequest[] = [];
  readonly computers = new Map<string, FakeHub>();
  readonly silentAddresses = new Set<string>();
  readonly guards = new GuardWatch();
  reachable = true;
  private routes: Route[] = [];
  private unanswered = new Set<Request>();
  private beating: ReturnType<typeof setInterval> | undefined;

  answer<P extends Path, M extends MethodOf<P>>(
    method: M,
    path: P,
    body:
      | SuccessOf<paths[P][M]>
      | ((request: FakeRequest) => SuccessOf<paths[P][M]> | Promise<SuccessOf<paths[P][M]>>),
  ) {
    this.respond(method, path, async (request) => {
      const answer: unknown = typeof body === 'function' ? await body(request) : body;
      return json(200, answer);
    });
  }

  fail<P extends Path>(
    method: MethodOf<P>,
    path: P,
    status: number,
    details: Partial<ErrorModel> = {},
  ) {
    this.respond(method, path, () => problem(status, details));
  }

  respond(method: string, path: string, respond: Respond) {
    const route = { method: method.toUpperCase(), pattern: patternOf(path), respond };
    this.routes = [route, ...this.routes];
  }

  countOf(method: string, path: string): number {
    const pattern = patternOf(path);
    return this.requests.filter(
      (request) => request.method === method.toUpperCase() && pattern.test(request.path),
    ).length;
  }

  readonly fetch = async (request: Request, init?: RequestInit): Promise<Response> => {
    const computer = this.computers.get(new URL(request.url).origin);
    if (computer) return computer.fetch(request, init);
    if (this.silentAddresses.has(new URL(request.url).origin)) return untilAborted(init?.signal);
    const { unanswered } = this;
    unanswered.add(request);
    try {
      return await this.handle(request, init);
    } finally {
      unanswered.delete(request);
    }
  };

  private async handle(request: Request, init?: RequestInit): Promise<Response> {
    const received = await read(request);
    this.requests.push(received);
    this.guards.look(received);
    if (!this.reachable) throw new TypeError('Network request failed');
    const route = this.routes.find(
      ({ method, pattern }) => method === received.method && pattern.test(received.path),
    );
    if (!route) return problem(501, { title: 'Not Implemented' });
    return Promise.race([route.respond(received), untilAborted(init?.signal)]);
  }

  reset() {
    this.routes = [];
    this.computers.clear();
    this.silentAddresses.clear();
    this.requests.length = 0;
    this.unanswered = new Set();
    this.reachable = true;
  }

  untilQuiet(): Promise<void> {
    return untilQuiet(() => this.unanswered.size === 0);
  }

  async connect() {
    if (lastSocket().closed) await waitFor(() => expect(lastSocket().closed).toBe(false));
    const socket = lastSocket();
    await act(async () => {
      socket.receiveEvent('ready');
      await Promise.resolve();
    });
    this.fallSilent();
    this.beating = setInterval(() => {
      if (!socket.closed) act(() => socket.receiveEvent('heartbeat'));
    }, heartbeat);
    await waitFor(() => expect(this.unanswered.size).toBe(0));
  }

  fallSilent() {
    clearInterval(this.beating);
  }

  publish({ type, data }: PublishedEvent) {
    act(() => lastSocket().receiveEvent(type, data));
  }

  disconnect() {
    act(() => lastSocket().drop());
  }
}

export function installFakeHub(): FakeHub {
  const hub = new FakeHub();
  const original = { fetch: globalThis.fetch, WebSocket: globalThis.WebSocket };

  beforeEach(() => {
    FakeSocket.opened = [];
    hub.reset();
    hub.guards.begin();
    Object.assign(globalThis, { fetch: hub.fetch, WebSocket: FakeSocket });
  });
  afterEach(() => {
    hub.fallSilent();
    Object.assign(globalThis, original);
    expect(hub.guards.end()).toEqual([]);
  });

  return hub;
}
