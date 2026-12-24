import type { AgentSession, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { problem } from '@/testing/fake-hub';

import { savedAttachments } from '../attachments/attachment-store';
import { installFakeAgents } from '../testing/fake-agents';
import { attachmentOf, installFakeAttachments } from '../testing/fake-attachments';
import { nextPhoto } from '../testing/fake-pictures';

jest.mock('expo-image-picker', () => jest.requireActual<object>('../testing/fake-pictures'));
jest.mock('expo-image-manipulator', () => jest.requireActual<object>('../testing/fake-pictures'));

const agents = installFakeAgents();
const { hub } = agents;
const attachments = installFakeAttachments(hub);

const photo = { type: 'image/jpeg', width: 1_200, height: 900 };
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const field = () => screen.getByLabelText('What should it do?');
const started = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => body as StartAgentsInputBody);

async function openStart(url = '/agents/start') {
  const app = await agents.open(url);
  await screen.findByLabelText('What should it do?');
  return app;
}

async function addPhoto(name: string) {
  nextPhoto(name, photo);
  press('Add pictures or files');
  fireEvent.press(await screen.findByRole('button', { name: 'Photos' }));
  await screen.findByRole('button', { name: `Remove ${name}` });
}

const uploaded = () =>
  waitFor(() => {
    const items = Object.values(savedAttachments()).flat();
    expect(items.map(({ id }) => id)).toEqual(attachments.known.received.map(({ id }) => id));
  });

function answerStarts(fieldsOf: (index: number) => Partial<AgentSession> = () => ({})) {
  hub.answer('post', '/agent-sessions', ({ body }) => {
    const { targets, prompt } = body as StartAgentsInputBody;
    return {
      items: (targets ?? []).map(({ nodeId, directory }, index) =>
        agents.session({
          nodeId,
          directory,
          prompt,
          attachments: attachments.known.received,
          ...fieldsOf(index),
        }),
      ),
    };
  });
}

test('a prompt may be a picture alone, and every agent gets it', async () => {
  answerStarts();
  await openStart();
  await addPhoto('a.jpg');
  await screen.findByRole('button', { name: 'Look at a.jpg' });
  await uploaded();
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
  fireEvent.press(screen.getByRole('checkbox', { name: /^laptop/ }));
  press(/^Start/);
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toMatchObject({ prompt: '', attachments: [attachmentOf(1).id] });
  await waitFor(() => expect(savedAttachments()).toEqual({}));
});

test('nothing starts without a picture that failed', async () => {
  answerStarts();
  hub.respond('post', '/agent-attachments', () => problem(503, { detail: 'not now' }));
  await openStart();
  await addPhoto('a.jpg');
  await screen.findByText('a.jpg was not uploaded. not now');
  fireEvent.changeText(field(), 'Fix this');
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
  press('Start');
  expect(
    await screen.findByText('It can start when everything above is uploaded.'),
  ).toBeOnTheScreen();
  expect(started()).toEqual([]);
  press('Remove a.jpg');
  await waitFor(() => expect(screen.queryByText(/not uploaded/)).not.toBeOnTheScreen());
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).not.toHaveProperty('attachments');
});

test('starting again takes the pictures of the first prompt along', async () => {
  answerStarts();
  const picture = attachmentOf(7);
  const session = agents.session({ state: 'stopped', prompt: 'See', attachments: [picture] });
  await openStart(`/agents/start?from=${session.id}`);
  expect(screen.getByRole('button', { name: 'Look at photo-7.jpg' })).toBeOnTheScreen();
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toMatchObject({ prompt: 'See', attachments: [picture.id] });
});

test('a picture of the first prompt can be left out, and stays out', async () => {
  answerStarts();
  const session = agents.session({
    state: 'stopped',
    prompt: 'See',
    attachments: [attachmentOf(7)],
  });
  await openStart(`/agents/start?from=${session.id}`);
  press('Remove photo-7.jpg');
  await waitFor(() => expect(screen.queryByLabelText('Remove photo-7.jpg')).not.toBeOnTheScreen());
  screen.unmount();
  await openStart(`/agents/start?from=${session.id}`);
  expect(screen.queryByLabelText('Remove photo-7.jpg')).toBeNull();
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).not.toHaveProperty('attachments');
});

test('what did not start is tried again with its pictures', async () => {
  answerStarts(() => ({ state: 'failed', failure: 'this computer runs an older version of tsyn' }));
  await openStart();
  await addPhoto('a.jpg');
  await uploaded();
  fireEvent.changeText(field(), 'Fix this');
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
  press('Start');
  fireEvent.press(await screen.findByRole('button', { name: /again/i }));
  expect(await screen.findByRole('button', { name: 'Remove a.jpg' })).toBeOnTheScreen();
  expect(field().props['value']).toBe('Fix this');
});
