import type * as ExpoRouter from 'expo-router';

import type * as FakeShell from '@/testing/fake-shell';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { DesktopLink } from '@/desktop/desktop-link';
import { hasUnsentText } from '@/desktop/unfinished-work';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { installFakeShell } from '@/testing/fake-shell';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';
import { findNamed, pageText, pressNamed } from '@/testing/find-in-browser';

import { Panel } from './panel';

jest.mock('expo-router', () => ({
  ...jest.requireActual<typeof ExpoRouter>('expo-router'),
  useIsFocused: () => true,
  usePathname: () => '/panel',
}));
jest.mock('@/testing/open-app', () => ({ openApp: jest.fn() }));
jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));

const shell = installFakeShell();
const agents = installFakeAgents();
const { hub } = agents;

const turn = (kind: 'focus' | 'blur') => doing(() => window.dispatchEvent(new Event(kind)));

let times = 0;
let remove: () => Promise<void>;

async function open(part: 'now' | 'copied' = 'now') {
  times += 1;
  await shell.show({ hub: hub.url, panelOpening: { part, times } });
  await turn('focus');
  await hub.connect();
  await hub.untilQuiet();
}

beforeEach(async () => {
  remove = await drawInBrowser(
    <>
      <DesktopLink />
      <Panel />
    </>,
    400,
    600,
  );
});

afterEach(async () => {
  await remove();
});

test('without a request it shows who works, and leads to the big window', async () => {
  const session = agents.session({ title: 'Repair the checkout' });
  await open();
  expect(pageText()).toContain('Repair the checkout');
  expect(pageText()).not.toContain('Needs your answer');
  await pressNamed(/^Repair the checkout/);
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith({
    category: 'agents',
    sessionId: session.id,
  });
  await pressNamed('New agent');
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith('start agent');
});

test('of many agents it shows the first ones and says how many more work', async () => {
  for (let one = 1; one <= 5; one += 1) agents.session({ title: `Task ${one}` });
  await open();
  expect(pageText()).toContain('Task 1');
  expect(pageText()).toContain('Task 5');
  expect(pageText()).not.toContain('more are working');
  agents.session({ title: 'Task 6' });
  await turn('blur');
  await open();
  expect(pageText().match(/Task \d/g)).toHaveLength(4);
  await pressNamed('2 more are working');
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith('page agents');
});

test('a request that waits is there at once, and going back shows the rest', async () => {
  const session = agents.session({ state: 'waiting', title: 'Deploy the shop' });
  agents.approval(session, { summary: 'command: make deploy' });
  await open();
  expect(pageText()).toContain('command: make deploy');
  expect(findNamed('Allow')).toBeDefined();
  await pressNamed('Back');
  expect(pageText()).toContain('Needs your answer');
  expect(findNamed(/^Deploy the shop/)).toBeUndefined();
  expect(findNamed('Allow')).toBeUndefined();
  await pressNamed(/^Review the request for Bash/);
  expect(findNamed('Allow')).toBeDefined();
  expect(shell.calls.openFromPanel).not.toHaveBeenCalled();
});

test('a typed answer stays while the panel is closed or shows the copied texts', async () => {
  const session = agents.session({ state: 'waiting' });
  const question = { text: 'Which name?', choices: [], multiple: false };
  agents.approval(session, { kind: 'question', questions: [question] });
  await open();
  const losesNothing = () => window.dispatchEvent(new Event('lose-work', { cancelable: true }));
  expect(losesNothing()).toBe(true);
  const field = document.querySelector('textarea');
  await doing(() => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      field,
      'The short one',
    );
    field?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await doing(() => {
    field?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });
  expect(shell.calls.hidePanel).toHaveBeenCalledTimes(1);
  await turn('blur');
  await open('copied');
  expect(hasUnsentText()).toBe(true);
  expect(losesNothing()).toBe(false);
  await open();
  expect(document.querySelector('textarea')?.value).toBe('The short one');
});

test('while it is closed it has no connection to the hub', async () => {
  await open();
  const sockets = FakeSocket.opened.length;
  expect(lastSocket().closed).toBe(false);
  await turn('blur');
  expect(lastSocket().closed).toBe(true);
  expect(FakeSocket.opened).toHaveLength(sockets);
  await turn('focus');
  expect(lastSocket().closed).toBe(false);
});

test('a window that hides without having had the focus loses its connection, too', async () => {
  await open();
  const isSeen = jest.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden');
  await doing(() => document.dispatchEvent(new Event('visibilitychange')));
  expect(lastSocket().closed).toBe(true);
  isSeen.mockReturnValue('visible');
  await doing(() => document.dispatchEvent(new Event('visibilitychange')));
  expect(lastSocket().closed).toBe(false);
  isSeen.mockRestore();
});
