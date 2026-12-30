import type { Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { CameraPlan } from 'tsynapse-native';

import { answerConnect } from '@/testing/answer-connect';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone, tsynapseNative } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { folderFrom, suggestedFolder } from './camera-folder';
import { CameraSection } from './camera-section';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const computer = (id: string, connected = true): Node => ({
  id,
  name: id,
  displayName: id,
  version: '1',
  os: 'linux',
  arch: 'amd64',
  capabilities: ['files'],
  withheldCapabilities: [],
  connected,
  connectedAt: '2026-01-02T03:04:05Z',
});

const running: CameraPlan = {
  computer: { id: 'attic', name: 'attic' },
  folder: 'Photos/Pocket phone',
  everything: false,
  onlyCharging: false,
  sent: 0,
  lastSentAt: null,
  waiting: 0,
  obstacle: null,
};

beforeEach(() => {
  resetPhone();
  answerConnect(hub);
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'Pocket phone' }),
      createDevice({ id: 'laptop' }),
      createDevice({ id: 'attic', hostsHub: true }),
    ],
  });
  hub.answer('get', '/nodes', { items: [computer('laptop'), computer('attic')] });
});

const theSwitch = () => screen.findByRole('switch', { name: 'Copy photos and videos' });

function show(plan: CameraPlan | null = null) {
  phone.camera = plan;
  const { camera } = tsynapseNative;
  if (camera) renderWithHub(hub, <CameraSection camera={camera} />);
}

test('one press asks Android and begins with a computer and a folder, and both can be changed', async () => {
  show();
  expect(await theSwitch()).not.toBeChecked();
  await screen.findByText('To attic, only on Wi-Fi');
  await waitFor(() => expect(hub.countOf('get', '/me')).toBe(1));
  fireEvent.press(await theSwitch());
  await screen.findByText('Photos/Pocket phone');
  expect(phone.calls).toEqual(['ask for photos']);
  expect(phone.camera).toMatchObject({ ...running, sent: 0 });
  fireEvent.press(screen.getByRole('radio', { name: 'laptop' }));
  await waitFor(() => expect(phone.camera?.computer.id).toBe('laptop'));
  fireEvent.press(screen.getByRole('radio', { name: 'Also all that are here' }));
  await waitFor(() => expect(phone.camera?.everything).toBe(true));
  fireEvent.press(screen.getByRole('switch', { name: 'Only while charging' }));
  await waitFor(() => expect(phone.camera?.onlyCharging).toBe(true));
  fireEvent.press(screen.getByRole('button', { name: /^Folder on the computer/ }));
  fireEvent.changeText(await screen.findByLabelText('Folder'), '../elsewhere');
  fireEvent.press(screen.getByRole('button', { name: 'Save' }));
  expect(await screen.findByText('Enter names with one / between them.')).toBeOnTheScreen();
  fireEvent.changeText(screen.getByLabelText('Folder'), 'Family/Summer');
  fireEvent.press(screen.getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(phone.camera?.folder).toBe('Family/Summer'));
  expect(phone.camera).toMatchObject({ everything: true, onlyCharging: true });
  fireEvent.press(await theSwitch());
  await waitFor(async () => expect(await theSwitch()).not.toBeChecked());
  expect(phone.camera).toBeNull();
});

test('stays off without access, and opens the settings when Android does not ask any more', async () => {
  phone.asksForPhotos = false;
  show();
  fireEvent.press(await theSwitch());
  await waitFor(() => expect(phone.calls).toEqual(['ask for photos', 'app info']));
  expect(await theSwitch()).not.toBeChecked();
});

test('says when Android shows only some photos, and asks for all of them', async () => {
  phone.photoAccess = 'selected';
  show(running);
  expect(
    await screen.findByText('Only the photos that you selected are copied.'),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Allow all photos' }));
  await waitFor(() =>
    expect(
      screen.queryByText('Only the photos that you selected are copied.'),
    ).not.toBeOnTheScreen(),
  );
  expect(phone.calls).toEqual(['ask for photos']);
});

test.each([
  [{ sent: 1, waiting: 0, obstacle: null }, '1 is copied.'],
  [
    { sent: 214, waiting: 12, obstacle: { reason: 'wifi', waiting: 12, detail: null } },
    '214 are copied. 12 wait. There is no Wi-Fi now.',
  ],
  [
    { sent: 0, waiting: 1, obstacle: { reason: 'charger', waiting: 1, detail: null } },
    '1 waits. The phone is not charging.',
  ],
  [
    {
      sent: 0,
      waiting: 2,
      obstacle: { reason: 'computer-refuses', waiting: 2, detail: 'no space' },
    },
    '2 wait. attic does not take them. It says: no space.',
  ],
] as const)('says how far it is: %j', async (progress, text) => {
  phone.photoAccess = 'all';
  show({ ...running, ...progress });
  expect(await screen.findByText(text)).toBeOnTheScreen();
});

test('the open page follows what the phone tells, and hears nothing after it is gone', async () => {
  phone.photoAccess = 'all';
  show({ ...running, waiting: 1 });
  expect(await screen.findByText('1 waits.')).toBeOnTheScreen();
  phone.camera = { ...running, sent: 1 };
  act(() => phone.cameraListeners.forEach((tell) => tell()));
  expect(await screen.findByText('1 is copied.')).toBeOnTheScreen();
  screen.unmount();
  expect(phone.cameraListeners.size).toBe(0);
});

test('a folder stays inside the one for received files', () => {
  expect(suggestedFolder('Sam/work phone')).toBe('Photos/Sam work phone');
  expect(suggestedFolder(undefined)).toBe('Photos');
  expect(folderFrom(' Family / Summer trip ')).toBe('Family/Summer trip');
  for (const wrong of ['', '/', '/etc', 'a//b', '../a', 'a/..', 'a/.', 'a'.repeat(256)]) {
    expect(folderFrom(wrong)).toBeUndefined();
  }
});
