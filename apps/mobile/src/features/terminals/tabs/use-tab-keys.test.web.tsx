import { onApple } from '@/keyboard/on-apple';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { useTerminalTabKeys } from './use-tab-keys';

const mockApp = { here: true };
const onStep = jest.fn();
const onClose = jest.fn();

jest.mock('@/desktop/shell', () => ({ findShell: () => (mockApp.here ? {} : undefined) }));
jest.mock('@/keyboard/on-apple', () => ({ onApple: jest.fn() }));

function Keys({ enabled }: { readonly enabled: boolean }) {
  useTerminalTabKeys({ enabled, onStep, onClose });
  return null;
}

async function draw({ enabled = true, covered = false } = {}) {
  return drawInBrowser(
    <>
      <div className="xterm" />
      {covered ? <div role="dialog" /> : null}
      <Keys enabled={enabled} />
    </>,
  );
}

async function press(key: string, keys: KeyboardEventInit, inside = false) {
  const target = (inside && document.querySelector('.xterm')) || document.body;
  const event = new KeyboardEvent('keydown', { key, ...keys, bubbles: true, cancelable: true });
  await doing(() => target.dispatchEvent(event));
}

async function askToClose() {
  const event = new Event('close-view', { cancelable: true });
  await doing(() => window.dispatchEvent(event));
  return event.defaultPrevented;
}

beforeEach(() => {
  mockApp.here = true;
  jest.mocked(onApple).mockReturnValue(false);
  onStep.mockReset();
  onClose.mockReset();
});

test('Ctrl and Tab go through the tabs, also from inside a terminal', async () => {
  const remove = await draw();
  await press('Tab', { ctrlKey: true });
  await press('Tab', { ctrlKey: true, shiftKey: true }, true);
  await press('Tab', {});
  await press('}', { code: 'BracketRight', metaKey: true, shiftKey: true });
  expect(onStep.mock.calls).toEqual([[1], [-1]]);
  await remove();
});

test('a Mac has the brackets too, and leaves its W to the menu', async () => {
  jest.mocked(onApple).mockReturnValue(true);
  const remove = await draw();
  await press('}', { code: 'BracketRight', metaKey: true, shiftKey: true });
  await press('{', { code: 'BracketLeft', metaKey: true, shiftKey: true });
  await press('w', { metaKey: true });
  expect(onStep.mock.calls).toEqual([[1], [-1]]);
  expect(onClose).not.toHaveBeenCalled();
  expect(await askToClose()).toBe(true);
  expect(onClose).toHaveBeenCalledTimes(1);
  await remove();
});

test('Ctrl and W close the tab, but inside a terminal they delete a word', async () => {
  const remove = await draw();
  await press('w', { ctrlKey: true }, true);
  expect(onClose).not.toHaveBeenCalled();
  await press('W', { ctrlKey: true, shiftKey: true }, true);
  await press('w', { ctrlKey: true });
  expect(onClose).toHaveBeenCalledTimes(2);
  await remove();
});

test.each([
  ['under a sheet', { covered: true }, true],
  ['away from the terminals', { enabled: false }, true],
  ['in a browser', {}, false],
])('nothing happens %s, and the window may close', async (_, state, here) => {
  mockApp.here = here;
  const remove = await draw(state);
  await press('Tab', { ctrlKey: true });
  await press('w', { ctrlKey: true });
  expect(await askToClose()).toBe(false);
  expect(onStep).not.toHaveBeenCalled();
  expect(onClose).not.toHaveBeenCalled();
  await remove();
});
