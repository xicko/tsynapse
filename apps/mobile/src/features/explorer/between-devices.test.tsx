import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerJob, ExplorerPlace } from '@tsynapse/api';

import { computer } from '@/features/agents/testing/fake-agents';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

import { useHeldEntriesStore, type HeldEntries } from './held-entries';
import { here } from './spot';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const home: ExplorerPlace = { id: 'home', kind: 'home', state: 'ready', can: ['write'] };
const nas: ExplorerPlace = { ...home, id: 'server:nas', kind: 'server', name: 'nas' };
const file = (name: string): ExplorerEntry => ({ name, kind: 'file', sizeBytes: 1_500 });

const row = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await row(name));

const copy = (more: Partial<ExplorerJob> = {}): ExplorerJob => ({
  id: 'job-1',
  deviceId: 'laptop',
  toDeviceId: 'desktop',
  kind: 'copy',
  state: 'running',
  names: ['a.jpg'],
  itemCount: 1,
  doneFiles: 0,
  doneBytes: 1_000,
  bytes: 4_000,
  problems: [],
  problemCount: 0,
  canUndo: false,
  startedAt: '2026-01-01T00:00:00Z',
  ...more,
});

const held: HeldEntries = {
  from: { deviceId: 'laptop', placeId: 'home', path: '' },
  folderName: 'Photos',
  wanted: { items: [{ placeId: 'home', path: 'a.jpg' }] },
  count: 1,
  name: 'a.jpg',
  moves: false,
};

let atTheLaptop: readonly ExplorerJob[];
let onTheDesktop: readonly ExplorerEntry[];

function tell(...jobs: readonly ExplorerJob[]) {
  atTheLaptop = jobs;
  act(() => jest.advanceTimersByTime(1));
  hub.publish({ type: 'explorer.job.updated', data: { deviceId: 'laptop', jobId: 'job-1' } });
}

const sentTo = (method: string, path: string) =>
  hub.requests.filter((sent) => sent.method === method && sent.path === path);

beforeEach(() => {
  resetPhone();
  atTheLaptop = [];
  onTheDesktop = [file('b.jpg')];
  act(() => useHeldEntriesStore.getState().hold(held));
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/nodes', {
    items: ['laptop', 'desktop'].map((id) => computer(id, { capabilities: ['explorer'] })),
  });
  hub.answer('get', '/explorer/places', { items: [home, nas] });
  hub.answer('get', '/explorer/entries', () => ({
    items: [...onTheDesktop],
    total: onTheDesktop.length,
    mark: 'as-it-is',
    canWrite: true,
  }));
  hub.answer('get', '/explorer/jobs', ({ query }: FakeRequest) => ({
    items: query['deviceId'] === 'laptop' ? [...atTheLaptop] : [],
  }));
  hub.answer('post', '/explorer/jobs', copy());
});

test('what is copied on one computer is put into a folder of another one', async () => {
  await openApp(hub, '/storage/browse?on=desktop&place=home&path=Trips');
  expect(await screen.findByText('From laptop · Photos')).toBeOnTheScreen();
  await press('Copy here');
  await waitFor(() => expect(sentTo('POST', '/explorer/jobs')).toHaveLength(1));
  expect(sentTo('POST', '/explorer/jobs')[0]?.body).toMatchObject({
    deviceId: 'laptop',
    kind: 'copy',
    items: [{ path: 'a.jpg' }],
    to: { deviceId: 'desktop', placeId: 'home', path: 'Trips' },
    whenThere: 'ask',
  });
  tell(copy());
  expect(await screen.findByText('Copying 1 item')).toBeOnTheScreen();
  expect(await screen.findByText('1 KB of 4 KB · From laptop')).toBeOnTheScreen();

  tell(copy({ state: 'waiting', isAway: true }));
  expect(await screen.findByText('No answer, tries again · From laptop')).toBeOnTheScreen();

  const question = { name: 'a.jpg', here: file('a.jpg'), there: file('a.jpg') };
  tell(copy({ state: 'asks', question }));
  hub.answer('post', '/explorer/jobs/{jobId}/answers', copy());
  expect(await screen.findByText('From laptop · Waits for your answer')).toBeOnTheScreen();
  await press('Replace');
  await waitFor(() => expect(sentTo('POST', '/explorer/jobs/job-1/answers')).toHaveLength(1));
  expect(sentTo('POST', '/explorer/jobs/job-1/answers')[0]?.query).toEqual({ deviceId: 'laptop' });

  onTheDesktop = [file('a.jpg'), file('b.jpg')];
  tell(copy({ state: 'done' }));
  expect(await screen.findByText('1 item copied')).toBeOnTheScreen();
  expect(await row(/^a\.jpg/)).toBeOnTheScreen();
});

test('the open folder shows what has arrived while the rest is on its way', async () => {
  await openApp(hub, '/storage/browse?on=desktop&place=home&path=');
  await press('Copy here');
  await waitFor(() => expect(sentTo('POST', '/explorer/jobs')).toHaveLength(1));
  onTheDesktop = [file('b.jpg'), file('c.jpg')];
  tell(copy({ doneFiles: 1 }));
  expect(await row(/^c\.jpg/)).toBeOnTheScreen();
  const looks = sentTo('GET', '/explorer/entries').length;
  onTheDesktop = [file('b.jpg'), file('c.jpg'), file('d.jpg')];
  tell(copy({ doneFiles: 2 }));
  await waitFor(() => expect(sentTo('GET', '/explorer/jobs').length).toBeGreaterThan(1));
  expect(sentTo('GET', '/explorer/entries')).toHaveLength(looks);
  act(() => jest.advanceTimersByTime(5_000));
  expect(await row(/^d\.jpg/)).toBeOnTheScreen();
});

test('it is stopped from the folder where it arrives', async () => {
  hub.answer('delete', '/explorer/jobs/{jobId}', undefined);
  await openApp(hub, '/storage/browse?on=desktop&place=home&path=');
  await press('Copy here');
  await waitFor(() => expect(sentTo('POST', '/explorer/jobs')).toHaveLength(1));
  tell(copy());
  await screen.findByText('Copying 1 item');
  atTheLaptop = [copy({ state: 'stopped' })];
  await press('Stop');
  expect(await screen.findByText('What was finished stays.')).toBeOnTheScreen();
  expect(sentTo('DELETE', '/explorer/jobs/job-1')[0]?.query).toEqual({ deviceId: 'laptop' });
});

test('it is tried again from the folder where it did not arrive', async () => {
  await openApp(hub, '/storage/browse?on=desktop&place=home&path=');
  await press('Copy here');
  await waitFor(() => expect(sentTo('POST', '/explorer/jobs')).toHaveLength(1));
  const reason = 'the other computer does not answer';
  const problems = [{ path: 'a.jpg', code: 'unreachable', reason }];
  tell(copy({ state: 'failed', canRetry: true, problems, problemCount: 1 }));
  expect(await screen.findByText('a.jpg: The other computer does not answer.')).toBeOnTheScreen();
  hub.answer('post', '/explorer/jobs/{jobId}/retry', () => {
    atTheLaptop = [copy()];
    return copy();
  });
  await press('Try again');
  expect(await screen.findByText('1 KB of 4 KB · From laptop')).toBeOnTheScreen();
  expect(sentTo('POST', '/explorer/jobs/job-1/retry')[0]?.query).toEqual({ deviceId: 'laptop' });
});

test('the computer that sends says where it goes', async () => {
  act(() => useHeldEntriesStore.getState().forget());
  atTheLaptop = [copy()];
  await openApp(hub, '/storage/browse?on=laptop&place=home&path=');
  expect(await screen.findByText('1 KB of 4 KB · To desktop')).toBeOnTheScreen();
});

test.each([
  ['a server of another computer', 'laptop', 'server:nas', /only to a disk, not to a server/],
  ['a computer, from this phone', here, 'home', /^Only to a folder on /],
])('nothing is offered for %s', async (_, from, place, why) => {
  act(() =>
    useHeldEntriesStore.getState().hold({ ...held, from: { ...held.from, deviceId: from } }),
  );
  await openApp(hub, `/storage/browse?on=desktop&place=${place}&path=`);
  expect(await screen.findByText(why)).toBeOnTheScreen();
  await row(/^b\.jpg/);
  expect(screen.queryByRole('button', { name: 'Copy here' })).not.toBeOnTheScreen();
});
