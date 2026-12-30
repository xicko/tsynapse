import type { AgentMessageInputBody, WaitingMessage } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Directory, Paths } from 'expo-file-system';

import { json, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';
import { openGlance } from '../testing/message-field';
import { attachmentOf, installFakeAttachments } from '../testing/fake-attachments';
import { camera, libraryAsked, nextPhoto, waitingPhotos } from '../testing/fake-pictures';

import { savedAttachments, useAttachmentStore } from './attachment-store';

jest.mock('expo-image-picker', () => jest.requireActual<object>('../testing/fake-pictures'));
jest.mock('expo-image-manipulator', () => jest.requireActual<object>('../testing/fake-pictures'));

const agents = installFakeAgents();
const { hub } = agents;
const attachments = installFakeAttachments(hub);

const messagesPath = '/agent-sessions/{sessionId}/messages';
const uploadPath = '/agent-attachments';
const photo = { type: 'image/jpeg', width: 1_200, height: 900 };
const large = { type: 'image/jpeg', width: 4_000, height: 3_000 };

const idAt = (number: number) => attachmentOf(number).id;
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const sendButton = () => button('Send the message');
const field = () => screen.getByLabelText('Message to the agent');

const sent = () =>
  hub.requests.filter(({ method, path }) => method === 'POST' && path.endsWith('/messages'));
const bodies = () => sent().map(({ body }) => body as AgentMessageInputBody);
const keys = () =>
  sent().map((request) =>
    (request as unknown as { headers: Headers }).headers.get('idempotency-key'),
  );

function copies(): readonly string[] {
  const folder = new Directory(Paths.cache, 'attachments');
  return folder.exists ? folder.list().map(({ name }) => name) : [];
}

async function openSession() {
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  return session;
}

async function choose(from: 'Photos' | 'Camera' | 'Files') {
  await waitFor(() => expect(screen.queryByRole('button', { name: from })).not.toBeOnTheScreen());
  fireEvent.press(button('Add pictures or files'));
  fireEvent.press(await screen.findByRole('button', { name: from }));
  if (camera.granted) await waitFor(() => expect(waitingPhotos()).toBe(0));
}

const addPhoto = async (name: string, picture: Parameters<typeof nextPhoto>[1] = photo) => {
  nextPhoto(name, picture);
  await choose('Photos');
};

const uploaded = (name: string) => screen.findByRole('button', { name: `Look at ${name}` });
const isReady = () => waitFor(() => expect(sendButton()).toBeEnabled());

beforeEach(() => {
  camera.granted = true;
  libraryAsked.length = 0;
  hub.answer('post', messagesPath, { queued: false });
});

test('a photo is made smaller, uploaded and goes with the message', async () => {
  await openSession();
  await addPhoto('IMG_1.HEIC', { ...large, type: 'image/heic' });
  await uploaded('IMG_1.jpg');
  await isReady();
  fireEvent.changeText(field(), 'What is wrong here?');
  fireEvent.press(sendButton());
  await waitFor(() => expect(bodies()).toHaveLength(1));

  const [received] = attachments.known.received;
  expect(received).toMatchObject({ name: 'IMG_1.jpg', mediaType: 'image/jpeg' });
  const bytes = new TextDecoder().decode(attachments.known.contents.get(received?.id ?? ''));
  expect(bytes).toContain('"width":2000,"height":1500');
  expect(bodies()).toEqual([{ text: 'What is wrong here?', attachments: [received?.id] }]);

  await waitFor(() => expect(screen.queryByLabelText('Remove IMG_1.jpg')).not.toBeOnTheScreen());
  expect(field().props['value']).toBe('');
  expect(savedAttachments()).toEqual({});
  expect(copies()).toEqual([]);
});

test('a message may be a picture alone, and one without pictures does not name any', async () => {
  await openSession();
  expect(sendButton()).toBeDisabled();
  await addPhoto('a.jpg');
  await isReady();
  fireEvent.press(sendButton());
  await waitFor(() => expect(bodies()).toEqual([{ text: '', attachments: [idAt(1)] }]));
  await waitFor(() => expect(sendButton()).toBeDisabled());
  fireEvent.changeText(field(), 'only words');
  fireEvent.press(sendButton());
  await waitFor(() => expect(bodies()[1]).toEqual({ text: 'only words' }));
});

test('a failed upload says so, holds the message back and can be tried again', async () => {
  await openSession();
  hub.respond('post', uploadPath, () => problem(507, { detail: 'the hub has no room left' }));
  fireEvent.changeText(field(), 'Look at this');
  await addPhoto('a.jpg');
  expect(
    await screen.findByText('a.jpg was not uploaded. the hub has no room left'),
  ).toBeOnTheScreen();
  expect(sendButton()).toBeDisabled();
  fireEvent.press(sendButton());
  fireEvent(field(), 'keyPress', {
    nativeEvent: { key: 'Enter', metaKey: true },
    preventDefault: () => undefined,
  });
  await agents.wait(100);
  expect(bodies()).toEqual([]);

  hub.respond('post', uploadPath, attachments.receive);
  fireEvent.press(button('Upload a.jpg again'));
  await isReady();
  expect(screen.queryByText(/was not uploaded/)).toBeNull();
  fireEvent.press(sendButton());
  await waitFor(() => expect(bodies()).toEqual([{ text: 'Look at this', attachments: [idAt(1)] }]));
});

test('the message waits for an upload that is on its way', async () => {
  await openSession();
  const slow = createGate();
  hub.respond('post', uploadPath, async (request) => {
    await slow.pass();
    return attachments.receive(request);
  });
  fireEvent.changeText(field(), 'Look at this');
  await addPhoto('a.jpg');
  expect(await screen.findByRole('progressbar', { name: 'Upload of a.jpg' })).toBeOnTheScreen();
  expect(await screen.findByText('50%', { includeHiddenElements: true })).toBeOnTheScreen();
  expect(sendButton()).toBeDisabled();
  slow.open();
  await isReady();
  expect(screen.queryByRole('progressbar')).toBeNull();
});

test('a message that takes long says that it is being sent', async () => {
  await openSession();
  const slow = createGate();
  hub.respond('post', messagesPath, async () => {
    await slow.pass();
    return json(202, { queued: false });
  });
  fireEvent.changeText(field(), 'Look at this');
  fireEvent.press(sendButton());
  await waitFor(() => expect(slow.wasReached()).toBe(true));
  expect(screen.queryByText('Sending…')).toBeNull();
  expect(await screen.findByText('Sending…')).toBeOnTheScreen();
  slow.open();
  await waitFor(() => expect(screen.queryByText('Sending…')).not.toBeOnTheScreen());
});

test('a lost connection and a refusal for good read differently', async () => {
  await openSession();
  hub.reachable = false;
  await addPhoto('a.jpg');
  expect(
    await screen.findByText('a.jpg was not uploaded. The hub did not get it.'),
  ).toBeOnTheScreen();
  expect(button('Upload a.jpg again')).toBeOnTheScreen();
  hub.reachable = true;
  fireEvent.press(button('Remove a.jpg'));
  await waitFor(() => expect(screen.queryByText(/was not uploaded/)).not.toBeOnTheScreen());

  hub.respond('post', uploadPath, () =>
    problem(413, { detail: 'a picture may have at most 10 MB' }),
  );
  await addPhoto('b.jpg');
  expect(await screen.findByText(/^b.jpg was not uploaded. a picture may have/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Upload b.jpg again' })).toBeNull();
});

test('a hub that is older than the app says that it takes none', async () => {
  await openSession();
  hub.respond('post', uploadPath, () => problem(404));
  await addPhoto('a.jpg');
  expect(await screen.findByText(/The hub needs an update for this/)).toBeOnTheScreen();
  expect(sendButton()).toBeDisabled();
});

test('a picture that is removed during its upload does not come back', async () => {
  await openSession();
  const slow = createGate();
  hub.respond('post', uploadPath, async (request) => {
    await slow.pass();
    return attachments.receive(request);
  });
  await addPhoto('a.jpg');
  await screen.findByRole('progressbar', { name: 'Upload of a.jpg' });
  fireEvent.press(button('Remove a.jpg'));
  slow.open();
  await agents.wait(500);
  expect(screen.queryByLabelText('Remove a.jpg')).toBeNull();
  expect(savedAttachments()).toEqual({});
  expect(copies()).toEqual([]);
});

test('a draft keeps its pictures when the page is closed and when the app starts again', async () => {
  const session = await openSession();
  await addPhoto('a.jpg');
  await isReady();
  hub.respond('post', uploadPath, () => problem(503, { detail: 'later' }));
  await addPhoto('b.jpg');
  await screen.findByText('b.jpg was not uploaded. later');
  screen.unmount();

  act(() => useAttachmentStore.setState({ byDraft: savedAttachments(), doing: {} }));
  hub.respond('post', uploadPath, attachments.receive);
  await agents.open(`/agents/${session.id}`);
  expect(await uploaded('a.jpg')).toBeOnTheScreen();
  expect(screen.getByText('b.jpg was not uploaded. The upload was interrupted.')).toBeOnTheScreen();
  expect(sendButton()).toBeDisabled();
  fireEvent.press(button('Upload b.jpg again'));
  await isReady();
  fireEvent.press(sendButton());
  await waitFor(() => expect(bodies()).toEqual([{ text: '', attachments: [idAt(1), idAt(2)] }]));
});

test('a picture whose copy the system cleared away has to be added again', async () => {
  const session = await openSession();
  hub.respond('post', uploadPath, () => problem(503, { detail: 'later' }));
  await addPhoto('a.jpg');
  await screen.findByText('a.jpg was not uploaded. later');
  screen.unmount();
  act(() => useAttachmentStore.setState({ byDraft: savedAttachments(), doing: {} }));
  new Directory(Paths.cache, 'attachments').delete();
  await agents.open(`/agents/${session.id}`);
  expect(
    await screen.findByText('a.jpg was not uploaded. It is no longer here. Add it again.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Upload a.jpg again' })).toBeNull();
  expect(sendButton()).toBeDisabled();
});

test('the same message has the same key when it is sent twice', async () => {
  await openSession();
  await addPhoto('a.jpg');
  await isReady();
  hub.fail('post', messagesPath, 503, { detail: 'not now' });
  fireEvent.press(sendButton());
  expect(await screen.findByText('not now')).toBeOnTheScreen();
  expect(screen.getByLabelText('Remove a.jpg')).toBeOnTheScreen();
  await isReady();
  fireEvent.press(sendButton());
  await waitFor(() => expect(keys()).toHaveLength(2));
  expect(keys()[0]).toBeTruthy();
  expect(keys()[1]).toBe(keys()[0]);
  await isReady();
  await addPhoto('b.jpg');
  await waitFor(() => expect(attachments.known.received).toHaveLength(2));
  await isReady();
  fireEvent.press(sendButton());
  await waitFor(() => expect(keys()).toHaveLength(3));
  expect(keys()[2]).not.toBe(keys()[0]);
});

test('what the hub no longer has is uploaded again before the next try', async () => {
  await openSession();
  await addPhoto('a.jpg');
  await isReady();
  hub.fail('post', messagesPath, 422, {
    type: 'urn:tsynapse:attachment-gone',
    detail: 'an attachment is no longer on the hub, add it again',
  });
  fireEvent.press(sendButton());
  await waitFor(() => expect(attachments.known.received).toHaveLength(2));
  hub.answer('post', messagesPath, { queued: false });
  await isReady();
  fireEvent.press(sendButton());
  await waitFor(() => expect(bodies().at(-1)).toEqual({ text: '', attachments: [idAt(2)] }));
});

test('a message with a picture waits for a computer that is away', async () => {
  agents.known.nodes = [computer('desk', { connected: false })];
  let waiting: WaitingMessage[] = [];
  hub.answer('get', messagesPath, () => ({ items: waiting }));
  const createdAt = new Date().toISOString();
  hub.answer('post', messagesPath, () => {
    const waits = { createdBy: 'phone', createdAt };
    waiting = [
      { id: idOf(901), text: '', attachments: attachments.known.received, ...waits },
      { id: idOf(902), text: 'And this', attachments: attachments.known.received, ...waits },
    ];
    return { queued: true };
  });
  await openSession();
  await hub.connect();
  await addPhoto('a.jpg');
  await isReady();
  fireEvent.press(sendButton());
  await openGlance(/^2 wait for desk/);
  expect(await screen.findByText('1 picture')).toBeOnTheScreen();
  expect(screen.getByText('With 1 picture')).toBeOnTheScreen();
  expect(button('Take back: 1 picture')).toBeOnTheScreen();
  expect(screen.queryByLabelText('Remove a.jpg')).toBeNull();
});

test('no more than twenty go at once', async () => {
  await openSession();
  for (let index = 0; index < 22; index += 1) nextPhoto(`p-${index}.jpg`, photo);
  await choose('Photos');
  expect(await screen.findByText('2 of them were not added.')).toBeOnTheScreen();
  expect(screen.getAllByLabelText(/^Remove p-/)).toHaveLength(20);
  expect(libraryAsked).toMatchObject([{ selectionLimit: 20 }]);
  fireEvent.press(button('Add pictures or files'));
  expect(await screen.findAllByText('Up to 20 can be sent together')).toHaveLength(3);
});

test('the camera works after the permission, and says what to do without it', async () => {
  await openSession();
  nextPhoto('5f3c.jpg', large);
  camera.granted = false;
  await choose('Camera');
  expect(await screen.findByText(/may not use the camera/)).toBeOnTheScreen();
  camera.granted = true;
  await choose('Camera');
  expect(await screen.findByRole('button', { name: /^Look at Photo \d{4}-/ })).toBeOnTheScreen();
});

test('the timeline shows the pictures of a prompt, and one opens large', async () => {
  const session = agents.session({ state: 'idle' });
  const file = attachmentOf(2, { name: 'log.txt', mediaType: 'text/plain' });
  agents.write(session, { kind: 'prompt', text: 'See', attachments: [attachmentOf(1), file] });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('log.txt')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Look at log.txt' })).toBeNull();
  fireEvent.press(button('Look at photo-1.jpg'));
  fireEvent.press(await screen.findByRole('button', { name: 'Close' }));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Close' })).not.toBeOnTheScreen(),
  );
});
