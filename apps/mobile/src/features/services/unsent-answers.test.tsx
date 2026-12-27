import { act, waitFor } from '@testing-library/react-native';

import { useDraftStore } from '@/drafts/draft-store';
import { addToDraft } from '@/drafts/use-draft';
import { useAttachmentStore } from '@/features/agents/attachments/attachment-store';
import { useCommentStore } from '@/features/agents/changes/comment-store';
import { HubSessionProvider } from '@/hub/hub-session';
import { useHubStore } from '@/hub/hub-store';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderInApp } from '@/testing/render-in-app';
import { untilQuiet } from '@/testing/turns';

import { UnsentAnswers } from './unsent-answers';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const appState = installFakeAppState();

beforeEach(() => {
  resetPhone();
  useHubStore.setState({ hubUrl: hub.url });
});

afterEach(() => jest.useRealTimers());

const draft = (name: string) => useDraftStore.getState().texts[`${hub.url}/${name}`];
const keyOf = (name: string, text: string) =>
  useDraftStore.getState().keyFor(`${hub.url}/${name}`, text, '');
const allTaken = () => waitFor(() => expect(phone.unsentAnswers).toEqual([]));
const open = () =>
  renderInApp(
    <HubSessionProvider hubUrl={hub.url}>
      <UnsentAnswers />
    </HubSessionProvider>,
  );
const comeBack = () => {
  appState.change('background');
  appState.change('active');
};

test('an answer that was not sent waits in the field where it was meant to go', async () => {
  addToDraft(hub.url, 'agent/one', 'Half a thought');
  phone.unsentAnswers = [
    { name: 'one/shade', text: 'run it again', key: null, sessionId: 'one' },
    { name: 'chat/n1/desk', text: 'on my way', key: null, chatWith: 'desk' },
    { name: 'chat/n2/', text: 'who is home?', key: null, chatWith: null },
  ];
  open();
  await allTaken();
  expect(draft('agent/one')).toBe('Half a thought\nrun it again');
  expect(draft('chat/desk')).toBe('on my way');
  expect(draft('note')).toBe('who is home?');

  appState.change('background');
  phone.unsentAnswers = [{ name: 'one/shade', text: 'and push it', key: null, sessionId: 'one' }];
  appState.change('active');
  await allTaken();
  expect(draft('agent/one')).toBe('Half a thought\nrun it again\nand push it');
});

test('an answer that may have arrived already keeps its key and waits for an empty field', async () => {
  addToDraft(hub.url, 'agent/one', 'Half a thought');
  phone.unsentAnswers = [
    { name: 'one/shade', text: 'run it again ', key: 'sent-before-1', sessionId: 'one' },
    { name: 'chat/n1/desk', text: 'on my way', key: 'sent-before-2', chatWith: 'desk' },
  ];
  open();
  await waitFor(() => expect(phone.unsentAnswers).toHaveLength(1));
  expect(keyOf('chat/desk', 'on my way')).toBe('sent-before-2');
  expect(draft('agent/one')).toBe('Half a thought');

  act(() => useDraftStore.getState().forget(`${hub.url}/agent/one`));
  comeBack();
  await allTaken();
  expect(draft('agent/one')).toBe('run it again');
  expect(keyOf('agent/one', 'run it again')).toBe('sent-before-1');
});

test('it also waits for pictures and comments, and comes when the field stays empty', async () => {
  jest.useFakeTimers();
  const pass = (millis: number) => act(() => jest.advanceTimersByTimeAsync(millis));
  const name = `${hub.url}/agent/one`;
  const picture = { key: 'p', name: 'a.png', mediaType: 'image/png', sizeBytes: 1, id: 'p-1' };
  const comment = { path: 'a.ts', side: 'new', line: 1, content: 'a', note: 'why?' } as const;
  useAttachmentStore.getState().keep(name, [picture]);
  useCommentStore.getState().keep(`${hub.url}/one`, [comment]);
  phone.unsentAnswers = [
    { name: 'one/shade/1', text: 'run it again', key: 'sent-before-1', sessionId: 'one' },
    { name: 'one/shade', text: 'and push it', key: 'sent-before-2', sessionId: 'one' },
  ];
  open();
  await pass(0);
  act(() => useAttachmentStore.getState().forget(name));
  await pass(5_000);
  expect(phone.unsentAnswers).toHaveLength(2);

  act(() => useCommentStore.getState().keep(`${hub.url}/one`, []));
  await pass(500);
  act(() => useDraftStore.getState().write(name, 'typed at once'));
  await pass(5_000);
  expect(draft('agent/one')).toBe('typed at once');

  act(() => useDraftStore.getState().forget(name));
  await pass(1_000);
  expect(draft('agent/one')).toBe('run it again');
  act(() => useDraftStore.getState().forget(name));
  await pass(1_000);
  expect(draft('agent/one')).toBe('and push it');
  expect(phone.unsentAnswers).toEqual([]);
});

test('an answer stays on the phone when a newer one took its place or the hub changed', async () => {
  const older = { name: 'one/shade', text: 'run it again', key: null, sessionId: 'one' };
  const newer = { ...older, text: 'stop there' };
  phone.unsentAnswers = [older];
  open();
  phone.unsentAnswers = [newer];
  await untilQuiet();
  expect(phone.unsentAnswers).toEqual([newer]);

  comeBack();
  useHubStore.setState({ hubUrl: 'http://other.test:7420' });
  await untilQuiet();
  expect(phone.unsentAnswers).toEqual([newer]);
  expect(draft('agent/one')).toBeUndefined();
});
