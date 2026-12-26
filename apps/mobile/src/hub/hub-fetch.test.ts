import {
  fetchWithoutRedirectsWithin,
  hubFetch,
  hubFetchWithin,
  UnreachableError,
} from './hub-fetch';
import { onLate, tellMoved } from './traffic';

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

test('a request can refuse to be sent somewhere else', async () => {
  const redirects: unknown[] = [];
  globalThis.fetch = ((_: Request, init?: RequestInit) => {
    redirects.push(init?.redirect);
    return Promise.reject(new TypeError('It was sent somewhere else.'));
  }) as typeof fetch;
  const send = fetchWithoutRedirectsWithin(1_000);
  expect(await failureOf(send(new Request(url)))).toBeInstanceOf(UnreachableError);
  await failureOf(hubFetch(new Request(url)));
  expect(redirects).toEqual(['error', undefined]);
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

test.each([
  ['an answer', () => Promise.resolve(new Response(null, { status: 204 }))],
  ['a failure', () => Promise.reject(new TypeError('Network request failed'))],
])('%s leaves nothing behind on a signal that outlives the request', async (_, answer) => {
  useFetch(answer);
  const { signal } = new AbortController();
  const listening = new Set<unknown>();
  const added = jest.spyOn(signal, 'addEventListener').mockImplementation((_type, listener) => {
    listening.add(listener);
  });
  jest.spyOn(signal, 'removeEventListener').mockImplementation((_type, listener) => {
    listening.delete(listener);
  });
  const request = new Request(url, { method: 'PATCH', body: 'a piece' });
  Object.defineProperty(request, 'signal', { value: signal });
  await failureOf(hubFetch(request));
  expect(added).toHaveBeenCalledTimes(1);
  expect(listening.size).toBe(0);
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

test('bytes that are no text arrive as they were sent', async () => {
  const bytes = Uint8Array.of(0x25, 0x50, 0x44, 0x46, 0xe2, 0xe3, 0xcf, 0xd3, 0xff, 0x00, 0x80);
  const headers = { 'content-type': 'application/pdf', 'content-range': 'bytes 0-10/90' };
  useFetch(() => Promise.resolve(new Response(bytes, { status: 206, headers })));
  const answer = await hubFetch(new Request(url));
  expect(answer.status).toBe(206);
  expect(answer.headers.get('content-range')).toBe('bytes 0-10/90');
  expect(new Uint8Array(await answer.arrayBuffer())).toEqual(bytes);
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

test('a cancellation still ends the contents of a file that are being read', async () => {
  const contents = answerWithoutEnd('application/octet-stream');
  let given: AbortSignal | undefined;
  useFetch((signal) => {
    given = signal;
    return contents();
  });
  const controller = new AbortController();
  await hubFetch(new Request(url, { signal: controller.signal }));
  expect(given?.aborted).toBe(false);
  controller.abort();
  expect(given?.aborted).toBe(true);
});

describe('when the hub is reached at another address', () => {
  const usual = 'http://hub.test:7420';
  const other = 'http://[fd7a:115c:a1e0::1]:7420';

  function useDeadAddress() {
    const asked: string[] = [];
    globalThis.fetch = ((request: Request, init?: RequestInit) => {
      asked.push(`${request.method} ${request.url} ${request.headers.get('range')}`);
      if (request.url.startsWith(other)) return Promise.resolve(Response.json({ moved: true }));
      return rejectWhenAborted(new Error('aborted'))(init?.signal ?? request.signal);
    }) as typeof fetch;
    return asked;
  }

  test('a read that waits goes on there', async () => {
    const asked = useDeadAddress();
    const answer = hubFetch(new Request(url, { headers: { range: 'bytes=0-9' } }));
    await jest.advanceTimersByTimeAsync(3_000);
    tellMoved(usual, other);
    expect(await (await answer).json()).toEqual({ moved: true });
    expect(asked).toEqual([`GET ${url} bytes=0-9`, `GET ${other}/api/v1/settings bytes=0-9`]);
  });

  test('a change without a key is not sent twice, because it may have arrived', async () => {
    const asked = useDeadAddress();
    const failure = failureOf(hubFetch(new Request(url, { method: 'POST', body: '{}' })));
    tellMoved(usual, other);
    expect(await failure).toBeInstanceOf(UnreachableError);
    expect(asked).toHaveLength(1);
  });

  describe('and a change has a key, so that the hub counts it once', () => {
    const change = () => {
      const headers = { 'Idempotency-Key': 'request-1' };
      return new Request(url, { method: 'POST', headers, body: '{"prompt":"Hi"}' });
    };

    function useAnswers(answer: (address: string) => Promise<Response>) {
      const sent: unknown[] = [];
      globalThis.fetch = (async (request: Request) => {
        const { origin } = new URL(request.url);
        const key = request.headers.get('Idempotency-Key');
        sent.push([request.method, origin, key, await request.text()]);
        return answer(origin);
      }) as typeof fetch;
      return sent;
    }

    const never = () => new Promise<never>(() => undefined);
    const breaks = () => Promise.reject(new TypeError('network error'));
    const sentTo = (address: string) => ['POST', address, 'request-1', '{"prompt":"Hi"}'];

    test('it is sent there once more, whole', async () => {
      const sent = useAnswers((address) =>
        address === other ? Promise.resolve(Response.json({ moved: true })) : never(),
      );
      const answer = hubFetch(change());
      await jest.advanceTimersByTimeAsync(3_000);
      tellMoved(usual, other);
      expect(await (await answer).json()).toEqual({ moved: true });
      expect(sent).toEqual([sentTo(usual), sentTo(other)]);
    });

    test('one that broke at once waits for the search', async () => {
      const stop = onLate(
        () => usual,
        () =>
          new Promise((resolve) => {
            setTimeout(() => {
              tellMoved(usual, other);
              resolve();
            }, 1_500);
          }),
      );
      const sent = useAnswers((address) =>
        address === other ? Promise.resolve(Response.json({ moved: true })) : breaks(),
      );
      const answer = hubFetch(change());
      await jest.advanceTimersByTimeAsync(1_500);
      expect((await answer).status).toBe(200);
      expect(sent).toEqual([sentTo(usual), sentTo(other)]);
      stop();
    });

    test('it is not sent a third time', async () => {
      const sent = useAnswers(never);
      const failure = failureOf(hubFetch(change()));
      await jest.advanceTimersByTimeAsync(3_000);
      tellMoved(usual, other);
      await jest.advanceTimersByTimeAsync(3_000);
      tellMoved(other, usual);
      expect(await failure).toBeInstanceOf(UnreachableError);
      expect(sent).toEqual([sentTo(usual), sentTo(other)]);
    });

    test('it fails like before when the hub answers nowhere', async () => {
      const sent = useAnswers(breaks);
      expect(await failureOf(hubFetch(change()))).toBeInstanceOf(UnreachableError);
      expect(sent).toHaveLength(1);
    });
  });

  test('a request to another computer stays where it is', async () => {
    const asked = useDeadAddress();
    const failure = failureOf(hubFetch(new Request(url)));
    tellMoved('http://other.test:7420', other);
    await jest.advanceTimersByTimeAsync(20_000);
    expect(await failure).toBeInstanceOf(UnreachableError);
    expect(asked).toHaveLength(1);
  });

  test('an answer that takes long and one that fails raise a doubt, a quick one does not', async () => {
    const doubt = jest.fn(() => Promise.resolve());
    const stop = onLate(() => usual, doubt);
    useFetch(() => Promise.resolve(Response.json({})));
    await hubFetch(new Request(url));
    await jest.advanceTimersByTimeAsync(3_000);
    expect(doubt).not.toHaveBeenCalled();
    useFetch(() => Promise.reject(new TypeError('network error')));
    await failureOf(hubFetch(new Request(url)));
    expect(doubt).toHaveBeenCalledTimes(1);
    useDeadAddress();
    const failure = failureOf(hubFetch(new Request(url)));
    await jest.advanceTimersByTimeAsync(2_500);
    expect(doubt).toHaveBeenCalledTimes(2);
    await jest.advanceTimersByTimeAsync(20_000);
    await failure;
    stop();
  });
});
