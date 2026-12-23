import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import {
  answerAsConnected,
  openShellTab,
  phone,
  pressTab,
  selectDevice,
  tablet,
} from '@/testing/open-shell-tab';

const hub = installFakeHub();
const inputPath = '/devices/{deviceId}/adb/input';

const field = () => screen.getByLabelText('Text to type');
const type = () => fireEvent.press(screen.getByRole('button', { name: 'Send text' }));
const sent = () => hub.requests.filter(({ path }) => path.endsWith('/adb/input'));

beforeEach(() => {
  answerAsConnected(hub);
  hub.respond('post', inputPath, () => new Response(null, { status: 204 }));
});

test('text is sent as it is and the field is emptied', async () => {
  await openShellTab(hub, 'Actions');
  expect(screen.getByRole('button', { name: 'Send text' })).toBeDisabled();
  fireEvent.changeText(field(), ` it's; "fine" $HOME `);
  type();
  await waitFor(() => expect(field().props.value).toBe(''));
  expect(sent().map(({ body }) => body)).toEqual([{ kind: 'text', text: ` it's; "fine" $HOME ` }]);
});

test('text that was not sent stays in the field', async () => {
  hub.fail('post', inputPath, 502, { detail: 'the device did not accept the input' });
  await openShellTab(hub, 'Actions');
  fireEvent.changeText(field(), 'hello');
  type();
  expect(await screen.findByText('the device did not accept the input')).toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Send text' })).toBeEnabled());
  expect(field().props.value).toBe('hello');
});

test('what is typed while the text before it is sent is kept', async () => {
  const sending = createGate();
  hub.respond('post', inputPath, async () => {
    await sending.pass();
    return new Response(null, { status: 204 });
  });
  await openShellTab(hub, 'Actions');
  fireEvent.changeText(field(), 'first');
  type();
  await waitFor(() => expect(sending.wasReached()).toBe(true));
  expect(screen.getByRole('button', { name: 'Send text' })).toBeDisabled();
  fireEvent.changeText(field(), 'second');
  sending.open();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Send text' })).toBeEnabled());
  expect(field().props.value).toBe('second');
});

test('letters that Android cannot type are pointed out before sending', async () => {
  await openShellTab(hub, 'Actions');
  fireEvent.changeText(field(), 'plain ~ text');
  expect(screen.queryByText(/plain English letters/)).toBeNull();
  fireEvent.changeText(field(), 'h\u00e9llo');
  expect(screen.getByText(/plain English letters/)).toBeOnTheScreen();
});

test('text for one device never goes to the next one', async () => {
  await openShellTab(hub, 'Actions');
  fireEvent.changeText(field(), 'for the phone');
  await selectDevice(phone, tablet);
  pressTab('Actions');
  expect(field().props.value).toBe('');
});
