import { clearMocks, mockIPC } from '@tauri-apps/api/mocks';

import desktopState from '@/testing/desktop-state.json';

import { findShell } from './shell.web';

const calls = jest.fn<Promise<unknown>, [string, unknown]>();
const scope: { window?: unknown; isTauri?: boolean } = globalThis;
const { window } = scope;

beforeEach(() => {
  calls.mockReset();
  scope.window = globalThis;
  scope.isTauri = true;
  mockIPC((command, parameters) => calls(command, parameters));
});
afterEach(() => {
  clearMocks();
  delete scope.isTauri;
  scope.window = window;
});

test('a browser has no desktop app', () => {
  scope.isTauri = false;
  expect(findShell()).toBeUndefined();
});

test('the page hears the state through its own channel', async () => {
  const seen = jest.fn();
  calls.mockImplementation((_, parameters) => {
    const { watcher } = parameters as { watcher: { onmessage: (state: unknown) => void } };
    watcher.onmessage(desktopState);
    return Promise.resolve();
  });
  await findShell()?.watch(seen);
  expect(calls).toHaveBeenCalledWith('watch', expect.anything());
  expect(seen).toHaveBeenCalledWith(desktopState);
});

test('a refusal arrives as an error with its reason', async () => {
  calls.mockRejectedValue('choose a folder for agents first');
  await expect(findShell()?.setAgent(true)).rejects.toThrow('choose a folder for agents first');
  expect(calls).toHaveBeenCalledWith('set_agent', { on: true });
});
