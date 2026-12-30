import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { PhoneJob, PhonePlace } from 'tsynapse-native';

import { fileJobs } from '@/testing/fake-file-jobs';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

import { useFolderLookStore } from './folder-look';
import { useHeldEntriesStore } from './held-entries';
import { explorerOfPhone } from './phone-provider';
import { here } from './spot';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const storage: PhonePlace = {
  id: 'storage',
  kind: 'storage',
  state: 'ready',
  can: ['write', 'trash'],
};
const inHere = { deviceId: here, placeId: 'storage', path: '' };

const row = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await row(name));

beforeEach(() => {
  resetPhone();
  act(() => useHeldEntriesStore.setState({ held: undefined }));
  act(() => useFolderLookStore.getState().change({ sort: 'name', view: 'list', hidden: false }));
  for (const path of ['/devices', '/nodes', '/agent-approvals', '/explorer/places'] as const) {
    hub.answer('get', path, { items: [] });
  }
  phone.places = [storage, { ...storage, id: 'trash', kind: 'trash', can: ['write'] }];
  phone.folders = { '': [{ name: 'old.txt', kind: 'file', sizeBytes: 5 }] };
});

function end(how: Partial<PhoneJob>) {
  fileJobs.all = fileJobs.all.map((job) => ({ ...job, state: 'done', ...how }));
}

test('a file of this phone goes to the trash and comes back, without the hub', async () => {
  await openApp(hub, '/storage/browse?on=here&place=storage');
  fireEvent(await row(/^old\.txt/), 'longPress');
  expect(await row('Rename')).toBeOnTheScreen();
  await press('Move to the trash');
  expect(await row('Stop')).toBeOnTheScreen();
  expect(fileJobs.wishes).toEqual([
    { kind: 'trash', whenThere: 'ask', items: [{ placeId: 'storage', path: 'old.txt' }] },
  ]);
  end({ canUndo: true });
  const [first] = await screen.findAllByRole('button', { name: 'Undo' });
  if (first) fireEvent.press(first);
  expect(fileJobs.calls).toEqual(['trash', 'undo job 1']);
  expect(hub.requests.filter(({ path }) => path.startsWith('/explorer/jobs'))).toEqual([]);
});

test('what stayed is told in the words of the app', async () => {
  await openApp(hub, '/storage/browse?on=here&place=storage');
  fireEvent(await row(/^old\.txt/), 'longPress');
  await press('Move to the trash');
  expect(await row('Stop')).toBeOnTheScreen();
  const reason = 'Android does not let the app in.';
  end({ problems: [{ path: 'old.txt', code: 'denied', reason }], problemCount: 1 });
  expect(await screen.findByText('1 item stayed where it was')).toBeOnTheScreen();
  expect(screen.getByText('old.txt: Android does not allow it.')).toBeOnTheScreen();
});

test('in the trash nothing gets a new name, and deleting asks', async () => {
  await openApp(hub, '/storage/browse?on=here&place=trash');
  fireEvent(await row(/^old\.txt/), 'longPress');
  expect(await row('Move')).toBeOnTheScreen();
  for (const name of ['Rename', 'New folder']) {
    expect(screen.queryByRole('button', { name })).not.toBeOnTheScreen();
  }
  await press('Delete');
  expect(await screen.findByText('Delete “old.txt”?')).toBeOnTheScreen();
  expect(fileJobs.calls).toEqual([]);
});

test.each([
  ['one file', false, ['old.txt']],
  ['several files', true, ['old.txt', 'new.txt']],
])('%s of the trash goes back to its folder, and that is undone, too', async (_, all, names) => {
  phone.folders = { '': names.map((name) => ({ name, kind: 'file' })) };
  await openApp(hub, '/storage/browse?on=here&place=trash');
  fireEvent(await row(/^old\.txt/), 'longPress');
  if (all) {
    await press('Select');
    fireEvent.press(await screen.findByRole('checkbox', { name: /^new\.txt/ }));
    expect(await screen.findByText('2 selected')).toBeOnTheScreen();
  }
  await press('Put back');
  await waitFor(() => expect(fileJobs.calls).toEqual(['restore']));
  expect(fileJobs.wishes).toMatchObject([{ kind: 'restore', whenThere: 'ask' }]);
  end({ canUndo: true });
  const told = all ? '2 items are back' : '1 item is back';
  expect((await screen.findAllByText(told)).length).toBeGreaterThan(0);
  const [first] = await screen.findAllByRole('button', { name: 'Undo' });
  if (first) fireEvent.press(first);
  await waitFor(() => expect(fileJobs.calls).toEqual(['restore', 'undo job 1']));
});

test('a taken name in the old folder is asked about', async () => {
  await openApp(hub, '/storage/browse?on=here&place=trash');
  fireEvent(await row(/^old\.txt/), 'longPress');
  await press('Put back');
  await waitFor(() => expect(fileJobs.calls).toEqual(['restore']));
  const old = { name: 'old.txt', kind: 'file' } as const;
  const question = { name: 'old.txt', here: old, there: old };
  fileJobs.all = fileJobs.all.map((job) => ({ ...job, state: 'asks', question }));
  await press('Keep both');
  await waitFor(() => expect(fileJobs.calls).toEqual(['restore', 'answer job 1 both']));
});

test.each([
  ['no-origin', 'Nobody noted where it was.', 'old.txt: Nobody noted where it was before.'],
  ['gone', 'The place is not there any more.', 'old.txt: This place is no longer connected.'],
] as const)(
  'a file with no way back (%s) says why and can be moved',
  async (code, reason, told) => {
    await openApp(hub, '/storage/browse?on=here&place=trash');
    fireEvent(await row(/^old\.txt/), 'longPress');
    await press('Put back');
    await waitFor(() => expect(fileJobs.calls).toEqual(['restore']));
    const problems = [{ path: 'old.txt', code, reason }];
    end({ state: 'failed', problems, problemCount: 1 });
    expect((await screen.findAllByText('Nothing was put back')).length).toBeGreaterThan(0);
    expect(screen.getAllByText(told).length).toBeGreaterThan(0);
    await press('Move');
    expect(useHeldEntriesStore.getState().held).toMatchObject({
      moves: true,
      count: 1,
      name: 'old.txt',
      wanted: { items: [{ placeId: 'trash', path: 'old.txt' }] },
    });
  },
);

test('outside the trash nothing is put back', async () => {
  await openApp(hub, '/storage/browse?on=here&place=storage');
  fireEvent(await row(/^old\.txt/), 'longPress');
  expect(await row('Move to the trash')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Put back' })).not.toBeOnTheScreen();
});

test('a whole folder counts as it was when it was read', async () => {
  const before = Date.now();
  const wish = { spot: inHere, sort: 'name', hidden: true, search: '' } as const;
  const folder = await explorerOfPhone?.list(wish, undefined, new AbortController().signal);
  const mark = folder?.mark ?? '';
  expect(Date.parse(mark)).toBeGreaterThanOrEqual(before);
  const allIn = { placeId: 'storage', path: '', hidden: true, except: ['a'], mark };
  await explorerOfPhone?.changes?.start({ deviceId: here, kind: 'delete', allIn });
  const { mark: seenAt, ...rest } = allIn;
  expect(fileJobs.wishes).toEqual([
    { kind: 'delete', whenThere: 'ask', allIn: { ...rest, seenAt } },
  ]);
});

test('an archive of this phone opens in place and is unpacked beside itself', async () => {
  phone.folders = {
    '': [{ name: 'Trip.zip', kind: 'file', sizeBytes: 5, isArchive: true }],
    'Trip.zip': [{ name: 'a.txt', kind: 'file', sizeBytes: 5 }],
  };
  await openApp(hub, '/storage/browse?on=here&place=storage');
  await press(/^Trip\.zip/);
  expect(await row(/^a\.txt/)).toBeOnTheScreen();
  await press('Unpack all');
  expect(await row('Stop')).toBeOnTheScreen();
  expect(fileJobs.wishes).toEqual([
    {
      kind: 'unzip',
      whenThere: 'ask',
      items: [{ placeId: 'storage', path: 'Trip.zip' }],
      to: { placeId: 'storage', path: '' },
    },
  ]);
});
