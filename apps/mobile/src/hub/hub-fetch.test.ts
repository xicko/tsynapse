import { hubFetch, hubFetchWithin, UnreachableError } from './hub-fetch';

const original = globalThis.fetch;
const url = 'http://hub.test:7420/api/v1/settings';
const json = { 'content-type': 'application/json' };

const failureOf = (answer: Promise<Response>) => answer.catch((error: unknown) => error);

function useFetch(answer: (signal: AbortSignal) => Promise<Response>) {
  globalThis.fetch = ((request: Request, init?: RequestInit) =>
    answer(init?.signal ?? request.signal)) as typeof fetch;
}

function rejectWhenAborted(error: Error) {
  return (signal: AbortSignal) =>
    new Promise<Response>((_, reject) => {
      signal.addEventListener('abort', () => reject(error));
    });
}

function answerWithoutEnd(type: string) {
  const response = new Response('', { headers: { 'content-type': type } });
  response.text = () => new Promise<never>(() => undefined);
  return () => Promise.resolve(response);
}

beforeEach(() => jest.useFakeTimers());
afterEach(() => {
  jest.useRealTimers();
  globalThis.fetch = original;
});

test.each([
  ['a browser', new DOMException('Aborted', 'AbortError')],
  ['a phone', new Error('fetch failed: Fetch request has been canceled')],
])('a read that hangs in %s becomes an unreachable hub', async (_, error) => {
  useFetch(rejectWhenAborted(error));
  const failure = failureOf(hubFetch(new Request(url)));
  await jest.advanceTimersByTimeAsync(20_000);
  expect(await failure).toBeInstanceOf(UnreachableError);
});

test('a body that never ends becomes an unreachable hub, also when nothing reports the abort', async () => {
  useFetch(answerWithoutEnd('application/json'));
  const failure = failureOf(hubFetch(new Request(url)));
  await jest.advanceTimersByTimeAsync(20_000);
  expect(await failure).toBeInstanceOf(UnreachableError);
});

test('a connection that breaks inside the body is an unreachable hub', async () => {
  const response = new Response('', { headers: json });
  response.text = () => Promise.reject(new TypeError('network error'));
  useFetch(() => Promise.resolve(response));
  expect(await failureOf(hubFetch(new Request(url)))).toBeInstanceOf(UnreachableError);
});

test('a write gets longer than a read, then says that the outcome is not known', async () => {
  useFetch(() => new Promise<never>(() => undefined));
  const settled = jest.fn();
  const failure = failureOf(hubFetch(new Request(url, { method: 'POST', body: '{}' })));
  void failure.then(settled);
  await jest.advanceTimersByTimeAsync(59_000);
  expect(settled).not.toHaveBeenCalled();
  await jest.advanceTimersByTimeAsync(1_000);
  expect(await failure).toMatchObject({
    name: 'UnreachableError',
    message: 'The hub did not answer. The change may or may not have been made.',
  });
});

test('a request can have a limit of its own', async () => {
  useFetch(() => new Promise<never>(() => undefined));
  const failure = failureOf(hubFetchWithin(300_000)(new Request(url)));
  await jest.advanceTimersByTimeAsync(299_000);
  expect(await Promise.race([failure, Promise.resolve('waiting')])).toBe('waiting');
  await jest.advanceTimersByTimeAsync(1_000);
  expect(await failure).toBeInstanceOf(UnreachableError);
});

test.each([
  ['before it was sent', true],
  ['while it runs', false],
])('a read that is cancelled %s stays a cancellation', async (_, early) => {
  let signal: AbortSignal | undefined;
  useFetch((given) => {
    signal = given;
    return new Promise<never>(() => undefined);
  });
  const controller = new AbortController();
  if (early) controller.abort();
  const failure = failureOf(hubFetch(new Request(url, { signal: controller.signal })));
  controller.abort();
  expect(await failure).toMatchObject({ name: 'AbortError' });
  expect(signal?.aborted).toBe(true);
});

test('the answer arrives whole, and no timer outlives it', async () => {
  useFetch(() =>
    Promise.resolve(
      new Response('{"name":"größe"}', { status: 409, headers: { ...json, etag: '7' } }),
    ),
  );
  const answer = await hubFetch(new Request(url));
  expect(answer.status).toBe(409);
  expect(answer.headers.get('etag')).toBe('7');
  expect(await answer.json()).toEqual({ name: 'größe' });
  expect(jest.getTimerCount()).toBe(0);
});

test('an answer without a body stays empty', async () => {
  useFetch(() => Promise.resolve(new Response(null, { status: 204 })));
  const answer = await hubFetch(new Request(url, { method: 'DELETE' }));
  expect(answer.status).toBe(204);
  expect(await answer.text()).toBe('');
});

test('the contents of a file are handed on without reading or limiting them', async () => {
  const contents = answerWithoutEnd('application/octet-stream');
  const sent = await contents();
  useFetch(() => Promise.resolve(sent));
  expect(await hubFetch(new Request(url))).toBe(sent);
  expect(jest.getTimerCount()).toBe(0);
});
