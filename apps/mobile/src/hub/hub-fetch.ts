import { t } from '@lingui/core/macro';
import { expectAnswer, onMoved, reportLate, searchFor } from './traffic';

const readLimit = 20_000;
const writeLimit = 60_000;
const fileContents = 'application/octet-stream';
const words = /^(?:text\/|application\/(?:[\w.-]+\+)?json\b)/i;

export const noAnswer = t`The hub did not answer.`;
const maybeMade = t`The hub did not answer. The change may or may not have been made.`;

export class UnreachableError extends Error {
  constructor(method: string, cause: unknown) {
    super(method === 'GET' ? noAnswer : maybeMade, { cause });
    this.name = 'UnreachableError';
  }
}

function isFileContents({ headers }: Response): boolean {
  return headers.get('content-type')?.startsWith(fileContents) ?? false;
}

async function readBody(response: Response): Promise<string | ArrayBuffer | null> {
  const type = response.headers.get('content-type');
  if (type === null || words.test(type)) return (await response.text()) || null;
  const bytes = await response.arrayBuffer();
  return bytes.byteLength > 0 ? bytes : null;
}

async function withBody(response: Response): Promise<Response> {
  if (isFileContents(response)) return response;
  const { status, statusText, headers } = response;
  return new Response(await readBody(response), { status, statusText, headers });
}

type Sending = {
  readonly limit: number;
  readonly init: RequestInit | undefined;
  readonly noteMove: (movedUrl: string) => void;
};

async function sendOnce(request: Request, { limit, init, noteMove }: Sending): Promise<Response> {
  const { signal } = request;
  const controller = new AbortController();
  let end: (reason: string) => void = () => undefined;
  const ended = new Promise<never>((_, reject) => {
    end = (reason) => {
      controller.abort();
      reject(new DOMException(reason, 'AbortError'));
    };
  });
  const cancel = () => end('The request was cancelled.');
  const release = () => signal.removeEventListener('abort', cancel);
  const stopExpecting = expectAnswer(request.url);
  const stopFollowing = onMoved(request.url, (movedUrl) => {
    noteMove(movedUrl);
    end('The hub is reached at another address now.');
  });
  const timer = setTimeout(() => end(`No answer within ${limit} ms.`), limit);
  signal.addEventListener('abort', cancel);
  if (signal.aborted) cancel();
  try {
    const answer = fetch(request, { ...init, signal: controller.signal }).then(withBody);
    const response = await Promise.race([answer, ended]);
    if (!isFileContents(response)) release();
    return response;
  } catch (cause) {
    release();
    if (signal.aborted) throw cause;
    void reportLate(request.url);
    throw new UnreachableError(request.method, cause);
  } finally {
    clearTimeout(timer);
    stopExpecting();
    stopFollowing();
  }
}

async function send(request: Request, limit: number, init?: RequestInit): Promise<Response> {
  const { method, headers, signal } = request;
  const kept = headers.has('Idempotency-Key') ? request.clone() : undefined;
  let movedUrl: string | undefined;
  const noteMove = (url: string) => {
    movedUrl = url;
  };
  try {
    return await sendOnce(request, { limit, init, noteMove });
  } catch (error) {
    if (kept) movedUrl ??= await searchFor(request.url);
    if (movedUrl === undefined || signal.aborted) throw error;
    if (method === 'GET') {
      return send(new Request(movedUrl, { method, headers, signal }), limit, init);
    }
    if (!kept) throw error;
    const body = await kept.text();
    const repeated = new Request(movedUrl, { method, headers, signal, body });
    return sendOnce(repeated, { limit, init, noteMove });
  }
}

export function hubFetchWithin(limit: number) {
  return (request: Request): Promise<Response> => send(request, limit);
}

export function fetchWithoutRedirectsWithin(limit: number) {
  return (request: Request): Promise<Response> => send(request, limit, { redirect: 'error' });
}

export function hubFetch(request: Request): Promise<Response> {
  return send(request, request.method === 'GET' ? readLimit : writeLimit);
}
