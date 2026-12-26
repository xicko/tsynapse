import { TextInput } from 'react-native';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { shortcutLabel, useArrowShortcut, useShortcut } from './use-shortcut';

const toggle = jest.fn();
const go = jest.fn();
let agent: jest.SpyInstance;

function Shortcut({ enabled }: { readonly enabled: boolean }) {
  useShortcut('b', toggle, { enabled, inTerminal: 'p' });
  return <p>{shortcutLabel('b')}</p>;
}

function Arrows({ enabled }: { readonly enabled: boolean }) {
  useArrowShortcut(go, enabled);
  return null;
}

async function press(
  key: string,
  keys: KeyboardEventInit = {},
  target: Element | null = document.body,
) {
  const event = new KeyboardEvent('keydown', { key, ...keys, bubbles: true, cancelable: true });
  await doing(() => target?.dispatchEvent(event));
  return event.defaultPrevented;
}

const shown = () => document.querySelector('p')?.textContent;

beforeEach(() => {
  toggle.mockClear();
  agent = jest.spyOn(navigator, 'userAgent', 'get');
});

afterEach(() => agent.mockRestore());

test.each([
  ['Macintosh; Intel Mac OS X 10_15_7', '⌘B', { metaKey: true }, { ctrlKey: true }],
  ['Windows NT 10.0; Win64; x64', 'Ctrl+B', { ctrlKey: true }, { metaKey: true }],
])('on %s the keys are %s', async (system, label, right, wrong) => {
  agent.mockReturnValue(system);
  const remove = await drawInBrowser(<Shortcut enabled />);
  expect(shown()).toBe(label);
  expect(await press('b', right)).toBe(true);
  expect(toggle).toHaveBeenCalledTimes(1);

  for (const keys of [{}, wrong, { ...right, shiftKey: true }, { ...right, altKey: true }]) {
    expect(await press('b', keys)).toBe(false);
  }
  await press('b', { ...right, repeat: true });
  expect(toggle).toHaveBeenCalledTimes(1);
  await remove();
  expect(await press('b', right)).toBe(false);
});

test('without names to hide the keys stay free', async () => {
  agent.mockReturnValue('Windows');
  const remove = await drawInBrowser(<Shortcut enabled={false} />);
  expect(await press('b', { ctrlKey: true })).toBe(false);
  expect(toggle).not.toHaveBeenCalled();
  await remove();
});

test('the keys work in a field, and Ctrl+B goes to the shell in a terminal', async () => {
  agent.mockReturnValue('Windows');
  const remove = await drawInBrowser(
    <>
      <Shortcut enabled />
      <TextInput testID="field" />
      <div className="xterm">
        <textarea id="terminal" />
      </div>
    </>,
  );
  const field = document.querySelector('[data-testid="field"]');
  const terminal = document.querySelector('#terminal');
  expect(await press('b', { ctrlKey: true }, field)).toBe(true);
  expect(toggle).toHaveBeenCalledTimes(1);
  expect(await press('b', { ctrlKey: true }, terminal)).toBe(false);
  expect(await press('P', { ctrlKey: true, shiftKey: true }, field)).toBe(false);
  expect(toggle).toHaveBeenCalledTimes(1);
  expect(await press('P', { ctrlKey: true, shiftKey: true }, terminal)).toBe(true);
  expect(toggle).toHaveBeenCalledTimes(2);

  agent.mockReturnValue('Macintosh');
  expect(await press('b', { metaKey: true }, terminal)).toBe(true);
  expect(toggle).toHaveBeenCalledTimes(3);
  await remove();
});

test('a keyboard with other letters has the same keys in the same places', async () => {
  agent.mockReturnValue('Windows');
  const remove = await drawInBrowser(<Shortcut enabled />);
  expect(await press('и', { ctrlKey: true, code: 'KeyB' })).toBe(true);
  expect(await press('в', { ctrlKey: true, code: 'KeyD' })).toBe(false);
  expect(await press('x', { ctrlKey: true, code: 'KeyB' })).toBe(false);
  expect(await press('Shift', { ctrlKey: true, code: 'ShiftLeft' })).toBe(false);
  expect(toggle).toHaveBeenCalledTimes(1);
  await remove();
});

test.each([
  ['Macintosh; Intel Mac OS X 10_15_7', { altKey: true, metaKey: true }, { altKey: true }],
  ['X11; Linux x86_64', { altKey: true }, { altKey: true, ctrlKey: true }],
])(
  'on %s an arrow goes to what is beside, and only with its keys',
  async (system, right, wrong) => {
    agent.mockReturnValue(system);
    go.mockClear();
    const remove = await drawInBrowser(<Arrows enabled />);
    expect(await press('ArrowLeft', right)).toBe(true);
    expect(go.mock.calls).toEqual([['left']]);
    expect(await press('ArrowLeft', wrong)).toBe(false);
    expect(await press('ArrowLeft')).toBe(false);
    expect(await press('a', right)).toBe(false);
    expect(go).toHaveBeenCalledTimes(1);
    await remove();
    const removeOther = await drawInBrowser(<Arrows enabled={false} />);
    expect(await press('ArrowLeft', right)).toBe(false);
    await removeOther();
  },
);
