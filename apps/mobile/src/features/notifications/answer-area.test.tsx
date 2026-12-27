import type { AnswerResult, ChatLine, Notification } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { useState } from 'react';
import { Text } from 'tamagui';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { AnswerArea } from './answer-area';

const hub = installFakeHub();
const path = '/notifications/{notificationId}/answers';
const chat: Notification = {
  id: 'n1',
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  appName: 'Example Chat',
  title: 'Ann',
  body: 'At six?',
  postedAt: '2026-01-02T03:04:05Z',
  answerable: true,
  buttons: [{ title: 'Mark as read', harmless: true }, { title: 'Delete' }],
};

const field = () => screen.getByLabelText('Answer Ann');
const answers = () => hub.requests.filter(({ path }) => path.endsWith('/answers'));

function PageToLeave({ notification }: { readonly notification: Notification }) {
  const [isLeft, setIsLeft] = useState(false);
  if (isLeft) return null;
  return (
    <>
      <AnswerArea notification={notification} />
      <Text onPress={() => setIsLeft(true)}>Leave</Text>
    </>
  );
}

function show(notification: Notification = chat, lines: readonly ChatLine[] = []) {
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'My phone' }),
      createDevice({ id: 'old', displayName: 'Old phone' }),
    ],
  });
  hub.answer('get', '/notifications/{notificationId}/chat', { items: lines });
  renderWithHub(hub, <PageToLeave notification={notification} />);
}

const endsWith = (outcome: AnswerResult['outcome']) => hub.answer('post', path, { outcome });

function write(text: string) {
  fireEvent.changeText(field(), text);
  fireEvent.press(screen.getByRole('button', { name: 'Send the answer' }));
}

test('an answer goes to the phone, and the field is empty again', async () => {
  endsWith('done');
  show();
  expect(await screen.findByText('On My phone')).toBeOnTheScreen();
  write('Yes, at six');
  expect(await screen.findByText('Answered on My phone')).toBeOnTheScreen();
  expect(answers()).toMatchObject([
    { path: '/notifications/n1/answers', body: { text: 'Yes, at six' } },
  ]);
  expect(field()).toHaveDisplayValue('');
});

test.each<[AnswerResult['outcome'], string, RegExp]>([
  ['gone', 'Nothing was sent', /^My phone does not show this notification any more/],
  ['off', 'Nothing was sent', /Turn it on there, under Background services/],
  ['unreachable', 'Nothing was sent', /^My phone did not fetch it/],
  ['unknown', 'Not confirmed', /Look into the chat before you send it again/],
])('says what to do when it ended as %s, and keeps the text', async (outcome, title, message) => {
  endsWith(outcome);
  show();
  await screen.findByText('On My phone');
  write(`Yes, ${outcome}`);
  expect(await screen.findByText(title)).toBeOnTheScreen();
  expect(screen.getByText(message)).toBeOnTheScreen();
  expect(field()).toHaveDisplayValue(`Yes, ${outcome}`);
});

test('an answer that did not arrive says so when its page was left', async () => {
  const phone = createGate();
  hub.respond('post', path, async () => {
    await phone.pass();
    return json(200, { outcome: 'unreachable' });
  });
  show();
  await screen.findByText('On My phone');
  write('Yes');
  await waitFor(() => expect(phone.wasReached()).toBe(true));
  fireEvent.press(screen.getByText('Leave'));
  expect(screen.queryByLabelText('Answer Ann')).toBeNull();
  phone.open();
  expect(await screen.findByText('Nothing was sent')).toBeOnTheScreen();
  expect(screen.getByText(/^My phone did not fetch it/)).toBeOnTheScreen();
});

test.each([
  ['answer', () => write('Yes'), 'Send the answer'],
  [
    'press',
    () => fireEvent.press(screen.getByRole('button', { name: 'Mark as read' })),
    'Mark as read',
  ],
])(
  'an %s that may have arrived keeps its key, one that did not gets a new one',
  async (_, begin, name) => {
    const keys: (string | null)[] = [];
    const answerWith = (response: () => Response) =>
      hub.respond('post', path, ({ headers }) => {
        keys.push(headers.get('Idempotency-Key'));
        return response();
      });
    answerWith(() => problem(502));
    show();
    await screen.findByText('On My phone');
    begin();
    expect(await screen.findByText('Not confirmed')).toBeOnTheScreen();
    answerWith(() => json(200, { outcome: 'unreachable' }));
    fireEvent.press(screen.getByRole('button', { name }));
    expect(await screen.findByText('Nothing was sent')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name }));
    await waitFor(() => expect(keys).toHaveLength(3));
    expect(keys[1]).toBe(keys[0]);
    expect(keys[2]).not.toBe(keys[0]);
  },
);

test('a harmless button is pressed at once, any other one after a question', async () => {
  endsWith('done');
  show();
  await screen.findByText('On My phone');
  fireEvent.press(screen.getByRole('button', { name: 'Mark as read' }));
  expect(await screen.findByText('“Mark as read” pressed on My phone')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Delete' }));
  expect(await screen.findByText('Press “Delete”?')).toBeOnTheScreen();
  expect(answers()).toHaveLength(1);
  fireEvent.press(screen.getByRole('button', { name: 'Press' }));
  await waitFor(() => expect(answers()[1]?.body).toEqual({ button: 'Delete' }));
});

test('the phone that still shows the message is the one that answers', async () => {
  show({
    ...chat,
    dismissedAt: '2026-01-02T03:05:00Z',
    alsoOn: [{ id: 'n2', deviceId: 'old', appId: 'com.example.chat', answerable: true }],
  });
  expect(await screen.findByText('On Old phone')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Mark as read' })).toBeNull();
});

test('nothing is offered for a notification that cannot be answered', () => {
  show({ ...chat, answerable: false, buttons: [] });
  expect(screen.queryByLabelText('Answer Ann')).toBeNull();
  expect(screen.queryByRole('button')).toBeNull();
});

const line = (id: string, sender: string, body: string): ChatLine => ({
  id,
  sender,
  body,
  postedAt: '2026-01-02T03:00:00Z',
});

test('the chat stands above the field: what came later, or else what came before', async () => {
  const opened = line('n1', 'Ann', 'At six?');
  show(chat, [line('n0', 'Ben', 'When do we meet?'), opened, line('n2', 'Ben', 'At seven!')]);
  expect(await screen.findByText('Later in this chat')).toBeOnTheScreen();
  expect(screen.getByText(/At seven!/)).toBeOnTheScreen();
  expect(screen.queryByText(/When do we meet/)).toBeNull();
  screen.unmount();
  show({ ...chat, id: 'n2' }, [opened, line('n2', 'Ben', 'At seven!')]);
  expect(await screen.findByText('Earlier in this chat')).toBeOnTheScreen();
  expect(screen.getByText(/At six/)).toBeOnTheScreen();
  expect(screen.queryByText(/At seven/)).toBeNull();
});

test('a message that stands alone has nothing above its field', async () => {
  show(chat, [line('n1', 'Ann', 'At six?')]);
  await waitFor(() => expect(hub.requests.some(({ path }) => path.endsWith('/chat'))).toBe(true));
  expect(await screen.findByText('On My phone')).toBeOnTheScreen();
  expect(screen.queryByText(/in this chat$/)).toBeNull();
});
