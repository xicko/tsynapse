import { saveLanguage } from '@/language/language';
import { answerConnect } from '@/testing/answer-connect';
import { installFakeHub, json } from '@/testing/fake-hub';

import { findHub, findHubProblem } from './check-hub';

const hub = installFakeHub();
const settings = { alertsEnabled: true, wakeEnabled: true, updatedAt: '2026-01-02T03:04:05Z' };

const check = (signal = new AbortController().signal) => findHubProblem(hub.url, signal);
const never = () => new Promise<never>(() => undefined);

afterEach(() => jest.useRealTimers());

test('a hub passes', async () => {
  hub.answer('get', '/settings', settings);
  expect(await check()).toBeUndefined();
});

test('a hub is asked in the language of the app', async () => {
  saveLanguage('mn');
  const asked: (string | null)[] = [];
  hub.respond('get', '/settings', ({ headers }) => {
    asked.push(headers.get('accept-language'));
    return json(200, settings);
  });
  await check();
  expect(asked).toEqual(['mn']);
});

test.each([
  [401, { detail: 'not on the tailnet' }, /refused this device: not on the tailnet/],
  [403, { detail: 'login not allowed' }, /refused this device: login not allowed/],
  [404, {}, /not a tsynapse hub/],
  [421, {}, /does not answer to this name/],
  [500, { detail: 'the database is away' }, /the database is away/],
])('a %i answer is explained', async (status, details, expected) => {
  hub.fail('get', '/settings', status, details);
  expect(await check()).toMatch(expected);
});

test('a login that the hub does not allow reads what to do', async () => {
  hub.fail('get', '/settings', 403, {
    type: 'urn:tsynapse:login-refused',
    detail: 'The hub does not allow this login.',
  });
  expect(await check()).toMatch(/^The hub does not allow this login\. Switch the account/);
});

test.each([
  ['a web page', () => new Response('<html></html>', { headers: { 'content-type': 'text/html' } })],
  ['other JSON', () => new Response('{"hello":1}', { headers: { 'content-type': 'json' } })],
  ['an empty answer', () => new Response(null, { status: 204 })],
  ['null', () => new Response('null')],
  ['a page that is missing', () => new Response('nope', { status: 403 })],
])('%s is not a hub', async (_, respond) => {
  hub.respond('get', '/settings', respond);
  expect(await check()).toMatch(/not a tsynapse hub/);
});

test('an unreachable hub is explained', async () => {
  hub.reachable = false;
  expect(await check()).toMatch(/did not answer/);
});

test('a silent hub is given up on after eight seconds', async () => {
  jest.useFakeTimers();
  hub.respond('get', '/settings', never);
  const found = check();
  await jest.advanceTimersByTimeAsync(7_900);
  const early = await Promise.race([found, Promise.resolve('still waiting')]);
  await jest.advanceTimersByTimeAsync(200);
  expect(early).toBe('still waiting');
  expect(await found).toMatch(/did not answer/);
});

test('a cancelled check reports nothing', async () => {
  hub.respond('get', '/settings', never);
  const controller = new AbortController();
  const found = check(controller.signal);
  controller.abort();
  await expect(found).rejects.toThrow();
});

test('a hub says which one it is, and a check without that answer is no check', async () => {
  const { signal } = new AbortController();
  answerConnect(hub, 'hub-7');
  expect(await findHub(hub.url, signal)).toEqual({ hubId: 'hub-7' });
  hub.fail('get', '/me', 500, { detail: 'the database is away' });
  expect((await findHub(hub.url, signal)).problem).toMatch(/the database is away/);
});
