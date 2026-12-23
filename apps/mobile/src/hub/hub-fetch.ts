const readLimit = 20_000;
const writeLimit = 60_000;
const fileContents = 'application/octet-stream';

export class UnreachableError extends Error {
  constructor(method: string, cause: unknown) {
    const message = 'The hub did not answer.';
    super(method === 'GET' ? message : `${message} The change may or may not have been made.`, {
      cause,
    });
    this.name = 'UnreachableError';
  }
}

function isFileContents({ headers }: Response): boolean {
  return headers.get('content-type')?.startsWith(fileContents) ?? false;
}

async function withBody(response: Response): Promise<Response> {
  if (isFileContents(response)) return response;
  const { status, statusText, headers } = response;
  const text = await response.text();
  return new Response(text || null, { status, statusText, headers });
}

async function send(request: Request, limit: number, init?: RequestInit): Promise<Response> {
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
    throw new UnreachableError(request.method, cause);
  } finally {
    clearTimeout(timer);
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
