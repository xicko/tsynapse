import type { Clip, Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { getImageAsync, getStringAsync, hasImageAsync, setImageAsync } from 'expo-clipboard';

import { encodeBase64 } from '@/features/terminals/connection/bytes';
import { installFakeHub, json } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';

import { CopiedScreen } from './copied-screen';

jest.mock('expo-clipboard', () => ({
  isPasteButtonAvailable: false,
  getImageAsync: jest.fn(),
  getStringAsync: jest.fn(() => Promise.resolve('')),
  hasImageAsync: jest.fn(() => Promise.resolve(true)),
  setImageAsync: jest.fn(() => Promise.resolve()),
}));

const hub = installFakeHub();
const minute = 60_000;
const pixels = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0xff, 0x00]);
const size = { width: 640, height: 480 };
let clips: Clip[] = [];
let settings: Partial<Settings> = {};

const from = (milliseconds: number) => new Date(Date.now() + milliseconds).toISOString();

const picture = (id: string): Clip => ({
  id,
  text: '',
  deviceId: 'desk',
  deviceName: 'desk',
  copiedAt: from(-minute),
  expiresAt: from(30 * minute),
  picture: { mediaType: 'image/png', sizeBytes: 1_200_000, ...size },
});

const answered = () => ({
  alertsEnabled: true,
  wakeEnabled: true,
  updatedAt: from(0),
  ...settings,
});

const row = () =>
  screen.findByRole('button', { name: /^Picture, 1.2 MB, desk .* deleted in 30 min/ });
const copied = (content: Uint8Array) =>
  jest.mocked(getImageAsync).mockResolvedValue({
    data: `data:image/png;base64,${encodeBase64(content)}`,
    size,
  });
const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));

beforeEach(() => {
  clips = [picture('1')];
  settings = { clipboardShared: true, clipboardPictures: true };
  jest.mocked(setImageAsync).mockClear();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/settings', answered);
  hub.answer('get', '/clips', ({ query }) => ({
    items: clips.filter(
      ({ picture: one }) => !one || (settings.clipboardPictures && query['pictures'] === 'true'),
    ),
  }));
  hub.answer('get', '/clips/pins', { items: [] });
  hub.answer('patch', '/settings', ({ body }) => {
    settings = { ...settings, ...(body as Partial<Settings>) };
    return answered();
  });
  hub.respond('get', '/clips/{clipId}/picture', () => {
    return new Response(pixels, { headers: { 'content-type': 'image/png' } });
  });
});

test('pictures come only after their own switch is on', async () => {
  settings = { clipboardShared: true, clipboardPictures: false };
  renderWithHub(hub, <CopiedScreen />);
  expect(await screen.findByText('Nothing here yet')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('switch', { name: 'Pictures, too' }));
  await waitFor(() => expect(settings.clipboardPictures).toBe(true));
  await hub.connect();
  hub.publish({ type: 'clipboard.updated', data: undefined });
  expect(await row()).toBeOnTheScreen();
});

test('pictures go by themselves only after one more switch, which an older hub does not have', async () => {
  settings = {
    clipboardShared: true,
    clipboardPictures: false,
    clipboardPicturesByThemselves: false,
  };
  renderWithHub(hub, <CopiedScreen />);
  const more = () => screen.queryByRole('switch', { name: 'New pictures, too' });
  const pictures = await screen.findByRole('switch', { name: 'Pictures, too' });
  expect(more()).toBeNull();
  fireEvent.press(pictures);
  await waitFor(() => expect(more()).toBeOnTheScreen());
  expect(more()).not.toBeChecked();
  fireEvent.press(await screen.findByRole('switch', { name: 'New pictures, too' }));
  await waitFor(() => expect(settings.clipboardPicturesByThemselves).toBe(true));
});

test('an older hub offers no switch for pictures and is not asked for them', async () => {
  settings = { clipboardShared: true };
  renderWithHub(hub, <CopiedScreen />);
  expect(await screen.findByText('Nothing here yet')).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Pictures, too' })).toBeNull();
  expect(hub.requests.filter(({ query }) => 'pictures' in query)).toEqual([]);
});

test('a press puts the whole picture into the clipboard', async () => {
  renderWithHub(hub, <CopiedScreen />);
  fireEvent.press(await row());
  await waitFor(() => expect(setImageAsync).toHaveBeenCalledWith(encodeBase64(pixels)));
  expect(await screen.findByText('Copied. You can paste it here now')).toBeOnTheScreen();
});

test('says it when the picture is gone in the meantime', async () => {
  hub.respond('get', '/clips/{clipId}/picture', () => json(404, { status: 404, title: 'Gone' }));
  renderWithHub(hub, <CopiedScreen />);
  fireEvent.press(await row());
  expect(await screen.findByText('Could not copy')).toBeOnTheScreen();
  expect(setImageAsync).not.toHaveBeenCalled();
});

test('sends the picture that was copied here, but not one that is too large', async () => {
  clips = [];
  const sent: Uint8Array[] = [];
  hub.respond('post', '/clips/pictures', ({ bytes, headers }) => {
    expect(headers.get('content-type')).toBe('application/octet-stream');
    sent.push(bytes);
    clips = [picture('2')];
    return json(201, clips[0]);
  });
  renderWithHub(hub, <CopiedScreen />);
  await screen.findByText('Nothing here yet');
  copied(new Uint8Array(10 * 1024 * 1024 + 1));
  await press('Send what I copied here');
  expect(await screen.findByText('The picture is too large')).toBeOnTheScreen();
  copied(pixels);
  await press('Send what I copied here');
  expect(await row()).toBeOnTheScreen();
  expect(sent.map((one) => [...one])).toEqual([[...pixels]]);
});

test('a picture that takes long says that it is being sent', async () => {
  const slow = createGate();
  hub.respond('post', '/clips/pictures', async () => {
    await slow.pass();
    return json(201, picture('2'));
  });
  copied(pixels);
  renderWithHub(hub, <CopiedScreen />);
  await press('Send what I copied here');
  expect(await screen.findByText('Sending…', {}, { timeout: 3_000 })).toBeOnTheScreen();
  slow.open();
  await waitFor(() => expect(screen.queryByText('Sending…')).not.toBeOnTheScreen());
});

test('without the switch only a text is read from the clipboard', async () => {
  settings = { clipboardShared: true, clipboardPictures: false };
  jest.mocked(hasImageAsync).mockClear();
  renderWithHub(hub, <CopiedScreen />);
  await press('Send what I copied here');
  await waitFor(() => expect(getStringAsync).toHaveBeenCalled());
  expect(hasImageAsync).not.toHaveBeenCalled();
});

test('deletes a picture', async () => {
  jest.useFakeTimers();
  hub.respond('delete', '/clips/{clipId}', () => {
    clips = [];
    return json(204, undefined);
  });
  renderWithHub(hub, <CopiedScreen />);
  fireEvent(await row(), 'longPress');
  await press('Delete');
  expect(await screen.findByText('Copied picture deleted')).toBeOnTheScreen();
  await untilRemoved();
  expect(clips).toEqual([]);
  jest.useRealTimers();
});
