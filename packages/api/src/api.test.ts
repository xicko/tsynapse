import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';

import { ApiError, createApi, hubEventTypes, parseHubEvent, socketUrl } from './index.ts';

test('requests go to the versioned API', async () => {
  const seen: string[] = [];
  const api = createApi({
    hubUrl: 'http://hub:7420/',
    fetch: (request) => {
      seen.push(`${request.method} ${request.url}`);
      return Promise.resolve(Response.json({ items: [] }));
    },
  });
  const { data } = await api.GET('/devices');
  assert.deepEqual(data?.items, []);
  assert.deepEqual(seen, ['GET http://hub:7420/api/v1/devices']);
});

test('each request goes to the address that the hub has then', async () => {
  const seen: string[] = [];
  let hubUrl = 'http://100.64.0.1:7420';
  const api = createApi({
    hubUrl: () => hubUrl,
    fetch: async (request) => {
      seen.push(`${request.url} ${await request.text()}`);
      return new Response(null, { status: 204 });
    },
  });
  const change = { params: { path: { deviceId: 'a b' } }, body: { name: 'desk' } } as const;
  await api.PATCH('/devices/{deviceId}/config', change);
  hubUrl = 'http://[fd7a:115c:a1e0::1]:7420';
  await api.PATCH('/devices/{deviceId}/config', change);
  assert.deepEqual(seen, [
    'http://100.64.0.1:7420/api/v1/devices/a%20b/config {"name":"desk"}',
    'http://[fd7a:115c:a1e0::1]:7420/api/v1/devices/a%20b/config {"name":"desk"}',
  ]);
});

test('the hub is asked in the language that is chosen then', async () => {
  const seen: (string | null)[] = [];
  let language = 'en';
  const api = createApi({
    hubUrl: 'http://hub:7420',
    fetch: (request) => {
      seen.push(request.headers.get('accept-language'));
      return Promise.resolve(Response.json({ items: [] }));
    },
    language: () => language,
  });
  await api.GET('/devices');
  language = 'mn';
  await api.GET('/devices');
  assert.deepEqual(seen, ['en', 'mn']);
});

test('a problem becomes an error with its status', async () => {
  const api = createApi({
    hubUrl: 'http://hub:7420',
    fetch: () =>
      Promise.resolve(
        Response.json(
          { status: 503, detail: 'the node is not connected' },
          {
            status: 503,
            headers: { 'content-type': 'application/problem+json', 'upload-offset': '7' },
          },
        ),
      ),
  });
  await assert.rejects(api.GET('/devices'), (error) => {
    assert.ok(error instanceof ApiError);
    assert.equal(error.status, 503);
    assert.equal(error.headers.get('upload-offset'), '7');
    assert.equal(error.message, 'the node is not connected');
    return true;
  });
});

test('unknown and broken events are dropped', () => {
  assert.equal(parseHubEvent('{'), undefined);
  assert.equal(parseHubEvent('{"type":"toString"}'), undefined);
  assert.equal(parseHubEvent('{"type":"ready"}')?.type, 'ready');
});

test('the event types match the server', async () => {
  const source = await readFile(
    new URL('../../../server/internal/events/types.go', import.meta.url),
    'utf8',
  );
  const server = [...source.matchAll(/Type = "([^"]+)"/g)].map((match) => match[1]);
  assert.deepEqual([...hubEventTypes].sort(), server.sort());
});

test('sockets use the matching scheme', () => {
  assert.equal(socketUrl('https://hub', '/events'), 'wss://hub/api/v1/events');
});
