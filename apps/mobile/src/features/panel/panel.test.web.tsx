import { act } from '@testing-library/react-native';

import type * as FakeShell from '@/testing/fake-shell';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { hasUnsentText } from '@/desktop/unfinished-work';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { installFakeShell } from '@/testing/fake-shell';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';

import { Panel } from './panel';

jest.mock('@/testing/open-app', () => ({ openApp: jest.fn() }));
jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));

const shell = installFakeShell();
const agents = installFakeAgents();
const { hub } = agents;

const text = () => document.body.textContent;
const named = (name: string | RegExp) =>
  [...document.querySelectorAll<HTMLElement>('button, [role=button], [role=tab]')].find((found) => {
    const label = found.getAttribute('aria-label') ?? found.textContent;
    return typeof name === 'string' ? label === name : name.test(label);
  });
const press = (name: string | RegExp) =>
  doing(() => {
    const found = named(name);
    if (!found) throw new Error(`Nothing is called ${name}: ${text()}`);
    found.click();
  });
const turn = (kind: 'focus' | 'blur') => doing(() => window.dispatchEvent(new Event(kind)));
const settle = (duration: number) =>
  act(() => new Promise<void>((resolve) => setTimeout(resolve, duration)));

let times = 0;
let remove: () => Promise<void>;

async function open(part: 'now' | 'copied' = 'now') {
  times += 1;
  await shell.show({ hub: hub.url, panelOpening: { part, times } });
  await turn('focus');
  await hub.connect();
  await settle(200);
}

beforeEach(async () => {
  remove = await drawInBrowser(<Panel />, 400, 600);
});

afterEach(async () => {
  await remove();
});

test('without a request it shows who works, and leads to the big window', async () => {
  const session = agents.session({ title: 'Repair the checkout' });
  await open();
  expect(text()).toContain('Repair the checkout');
  expect(text()).not.toContain('Needs your answer');
  await press(/^Repair the checkout/);
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith({
    category: 'agents',
    sessionId: session.id,
  });
  await press('New agent');
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith('start agent');
});

test('a request that waits is there at once, and going back shows the rest', async () => {
  const session = agents.session({ state: 'waiting', title: 'Deploy the shop' });
  agents.approval(session, { summary: 'command: make deploy' });
  await open();
  expect(text()).toContain('command: make deploy');
  expect(named('Allow')).toBeDefined();
  await press('Back');
  expect(text()).toContain('Needs your answer');
  expect(named(/^Deploy the shop/)).toBeUndefined();
  expect(named('Allow')).toBeUndefined();
  await press(/^Review the request for Bash/);
  expect(named('Allow')).toBeDefined();
  expect(shell.calls.openFromPanel).not.toHaveBeenCalled();
});

test('a typed answer stays while the panel is closed or shows the copied texts', async () => {
  const session = agents.session({ state: 'waiting' });
  const question = { text: 'Which name?', choices: [], multiple: false };
  agents.approval(session, { kind: 'question', questions: [question] });
  await open();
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
  await settle(20);
  expect(shell.calls.hidePanel).toHaveBeenCalledTimes(1);
  await turn('blur');
  await open('copied');
  expect(hasUnsentText()).toBe(true);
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
