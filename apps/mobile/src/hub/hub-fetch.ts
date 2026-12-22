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

async function withBody(response: Response): Promise<Response> {
  const { status, statusText, headers } = response;
  if (headers.get('content-type')?.startsWith(fileContents)) return response;
  const text = await response.text();
  return new Response(text || null, { status, statusText, headers });
}

async function send(request: Request, limit: number): Promise<Response> {
  const controller = new AbortController();
  let timer: ReturnType<typeof setTimeout> | undefined;
  const ended = new Promise<never>((_, reject) => {
    const end = (reason: string) => {
      controller.abort();
      reject(new DOMException(reason, 'AbortError'));
    };
    const cancel = () => end('The request was cancelled.');
    timer = setTimeout(() => end(`No answer within ${limit} ms.`), limit);
    request.signal.addEventListener('abort', cancel);
    if (request.signal.aborted) cancel();
  });
  try {
    const answer = fetch(request, { signal: controller.signal }).then(withBody);
    return await Promise.race([answer, ended]);
  } catch (cause) {
    if (request.signal.aborted) throw cause;
    throw new UnreachableError(request.method, cause);
  } finally {
    clearTimeout(timer);
  }
}

export function hubFetchWithin(limit: number) {
  return (request: Request): Promise<Response> => send(request, limit);
}

export function hubFetch(request: Request): Promise<Response> {
  return send(request, request.method === 'GET' ? readLimit : writeLimit);
}
