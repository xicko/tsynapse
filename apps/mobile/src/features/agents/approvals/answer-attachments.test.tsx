import type { AgentQuestion } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { createGate } from '@/testing/gate';

import { installFakeAgents } from '../testing/fake-agents';
import { attachmentOf, installFakeAttachments } from '../testing/fake-attachments';
import { nextPhoto, waitingPhotos } from '../testing/fake-pictures';

import { savedAttachments } from '../attachments/attachment-store';

jest.mock('expo-image-picker', () => jest.requireActual<object>('../testing/fake-pictures'));
jest.mock('expo-image-manipulator', () => jest.requireActual<object>('../testing/fake-pictures'));

const agents = installFakeAgents();
const { hub } = agents;
const attachments = installFakeAttachments(hub);

const decisionPath = '/agent-approvals/{approvalId}/decision';
const doubleTap = 1_000;
const photo = { type: 'image/jpeg', width: 1_200, height: 900 };

const layout: AgentQuestion = {
  text: 'Which layout is right?',
  choices: [{ label: 'Two columns' }, { label: 'One column' }],
  multiple: false,
  takesAttachments: true,
};
const broken: AgentQuestion = {
  text: 'What does it look like now?',
  choices: [],
  multiple: false,
  takesAttachments: true,
};

const idAt = (number: number) => attachmentOf(number).id;
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

async function openQuestion(...questions: readonly AgentQuestion[]) {
  const session = agents.session({ state: 'waiting' });
  const approval = agents.approval(session, {
    kind: 'question',
    tool: 'question',
    summary: questions.map(({ text }) => text).join('\n\n'),
    questions,
  });
  await agents.open(`/agents/approvals/${approval.id}`);
  await screen.findByTestId('approval-request');
  await screen.findByText(/^desk · /);
  await agents.wait(doubleTap);
  return approval;
}

async function addPhoto(name: string, question = 0) {
  nextPhoto(name, photo);
  const paperclip = screen.getAllByRole('button', { name: 'Add pictures or files' })[question];
  if (!paperclip) throw new Error(`question ${question} takes no pictures`);
  fireEvent.press(paperclip);
  fireEvent.press(await screen.findByRole('button', { name: 'Photos' }));
  await waitFor(() => expect(waitingPhotos()).toBe(0));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Photos' })).not.toBeOnTheScreen(),
  );
}

test('a picture goes along with the choice that is tapped', async () => {
  await openQuestion(layout);
  expect(screen.queryByRole('button', { name: 'Send' })).toBeNull();
  await addPhoto('a.jpg');
  await waitFor(() => expect(button('Two columns')).toBeEnabled());
  fireEvent.press(button('Two columns'));
  expect(await screen.findByText(/^Answered from/)).toBeOnTheScreen();
  expect(answers()).toEqual([
    { decision: 'allow', answers: [{ choices: [0], attachments: [idAt(1)] }] },
  ]);
  expect(screen.getByText('With a picture or file')).toBeOnTheScreen();
  expect(savedAttachments()).toEqual({});
});

test('a picture alone is an answer, and nothing is sent before it is uploaded', async () => {
  const slow = createGate();
  hub.respond('post', '/agent-attachments', async (request) => {
    await slow.pass();
    return attachments.receive(request);
  });
  await openQuestion(layout);
  await addPhoto('a.jpg');
  await waitFor(() => expect(slow.wasReached()).toBe(true));
  expect(screen.getByText('Not every picture or file is uploaded yet.')).toBeOnTheScreen();
  expect(button('Send')).toBeDisabled();
  fireEvent.press(button('Two columns'));
  await agents.wait(100);
  expect(answers()).toEqual([]);
  slow.open();
  await waitFor(() => expect(button('Send')).toBeEnabled());
  fireEvent.press(button('Send'));
  await waitFor(() =>
    expect(answers()).toEqual([{ decision: 'allow', answers: [{ attachments: [idAt(1)] }] }]),
  );
});

test('each question keeps its own pictures', async () => {
  await openQuestion(layout, broken);
  fireEvent.press(screen.getByRole('radio', { name: 'One column' }));
  expect(screen.getByText('1 of 2 answered')).toBeOnTheScreen();
  await addPhoto('a.jpg', 1);
  expect(await screen.findByText('2 of 2 answered')).toBeOnTheScreen();
  fireEvent.press(button('Send'));
  await waitFor(() =>
    expect(answers()).toEqual([
      { decision: 'allow', answers: [{ choices: [1] }, { attachments: [idAt(1)] }] },
    ]),
  );
});

test('what the hub no longer has is uploaded again before the next try', async () => {
  await openQuestion(broken);
  await addPhoto('a.jpg');
  await waitFor(() => expect(button('Send')).toBeEnabled());
  hub.fail('post', decisionPath, 422, {
    type: 'urn:tsynapse:attachment-gone',
    detail: 'an attachment is no longer on the hub, add it again',
  });
  fireEvent.press(button('Send'));
  expect(await screen.findByText('Your answer was not confirmed')).toBeOnTheScreen();
  await waitFor(() => expect(attachments.known.received).toHaveLength(2));
  await waitFor(() => expect(button('Send')).toBeEnabled());
  fireEvent.press(button('Send'));
  await waitFor(() =>
    expect(answers().at(-1)).toEqual({
      decision: 'allow',
      answers: [{ attachments: [idAt(2)] }],
    }),
  );
});

test('a question of an older computer takes no pictures', async () => {
  const { takesAttachments: _, ...older } = layout;
  await openQuestion(older);
  const page = within(screen.getByTestId('approval-request'));
  expect(page.queryByRole('button', { name: 'Add pictures or files' })).toBeNull();
});
