import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';

import { ApiError, createApi, hubEventTypes, parseHubEvent, socketUrl } from './index.ts';

test('requests go to the versioned API', async () => {
  const seen: string[] = [];
  const api = createApi({
    hubUrl: 'http://hub:7420/',
    fetch: async (request) => {
      seen.push(`${request.method} ${request.url}`);
      return Response.json({ items: [] });
    },
  });
  const { data } = await api.GET('/devices');
  assert.deepEqual(data?.items, []);
  assert.deepEqual(seen, ['GET http://hub:7420/api/v1/devices']);
});

test('a problem becomes an error with its status', async () => {
  const api = createApi({
    hubUrl: 'http://hub:7420',
    fetch: async () =>
      Response.json(
        { status: 503, detail: 'the node is not connected' },
        {
          status: 503,
          headers: { 'content-type': 'application/problem+json', 'upload-offset': '7' },
        },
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
