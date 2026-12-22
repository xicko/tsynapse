import { hubFetch, UnreachableError } from './hub-fetch';

const original = globalThis.fetch;
const url = 'http://hub.test:7420/api/v1/settings';

function hang(request: Request, init?: RequestInit): Promise<Response> {
  const signal = init?.signal ?? request.signal;
  return new Promise((_, reject) => {
    signal.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')));
  });
}

beforeEach(() => {
  jest.useFakeTimers();
  globalThis.fetch = hang as typeof fetch;
});
afterEach(() => {
  jest.useRealTimers();
  globalThis.fetch = original;
});

test('a read that hangs becomes an unreachable hub', async () => {
  const failure = hubFetch(new Request(url)).catch((error: unknown) => error);
  await jest.advanceTimersByTimeAsync(20_000);
  expect(await failure).toBeInstanceOf(UnreachableError);
});

test('a write is not cut off, since the hub may have done it', async () => {
  const settled = jest.fn();
  void hubFetch(new Request(url, { method: 'POST', body: '{}' })).then(settled, settled);
  await jest.advanceTimersByTimeAsync(120_000);
  expect(settled).not.toHaveBeenCalled();
});

test('a cancelled read stays a cancellation', async () => {
  const controller = new AbortController();
  const failure = hubFetch(new Request(url, { signal: controller.signal })).catch(
    (error: unknown) => error,
  );
  controller.abort();
  expect(await failure).not.toBeInstanceOf(UnreachableError);
});

test('no timer outlives an answer', async () => {
  globalThis.fetch = () => Promise.resolve(new Response('{}'));
  await hubFetch(new Request(url));
  expect(jest.getTimerCount()).toBe(0);
});
