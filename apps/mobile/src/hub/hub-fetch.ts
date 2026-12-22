const readTimeout = 20_000;

export class UnreachableError extends Error {
  constructor(cause: unknown) {
    super('The hub did not answer.', { cause });
    this.name = 'UnreachableError';
  }
}

async function send(request: Request, signal: AbortSignal): Promise<Response> {
  try {
    return await fetch(request, { signal });
  } catch (cause) {
    if (request.signal.aborted) throw cause;
    throw new UnreachableError(cause);
  }
}

export function hubFetch(request: Request): Promise<Response> {
  if (request.method !== 'GET') return send(request, request.signal);
  const controller = new AbortController();
  const abort = () => controller.abort();
  request.signal.addEventListener('abort', abort);
  if (request.signal.aborted) abort();
  const timer = setTimeout(abort, readTimeout);
  return send(request, controller.signal).finally(() => clearTimeout(timer));
}
