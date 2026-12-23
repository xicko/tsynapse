import { Terminal } from '@xterm/xterm';

import { createHost, installBrowser } from '../testing/create-host';

import { limitMemory, linkCount } from './limit-memory';

beforeAll(installBrowser);
beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

type Core = {
  readonly _themeService: { readonly colors: Record<string, { readonly clear: () => void }> };
  readonly _renderService: {
    readonly _renderer: {
      readonly value: { readonly _widthCache: { readonly clear: () => void } };
    };
  };
};

function openTerminal() {
  const terminal = new Terminal({
    allowProposedApi: true,
    minimumContrastRatio: 4.5,
    cols: 100,
    rows: 50,
  });
  terminal.open(createHost(100, 50));
  limitMemory(terminal);
  const core = Reflect.get(terminal, '_core') as Core;
  const { colors } = core._themeService;
  const caches = [
    colors['contrastCache'],
    colors['halfContrastCache'],
    core._renderService._renderer.value._widthCache,
  ];
  const clears = caches.map((cache) => jest.spyOn(cache as { clear: () => void }, 'clear'));
  const print = async (text: string) => {
    terminal.write(text);
    await jest.advanceTimersByTimeAsync(100);
  };
  return { terminal, print, cleared: () => clears.map((clear) => clear.mock.calls.length) };
}

test('what the emulator remembers of drawn cells is forgotten after every 100,000', async () => {
  const { terminal, print, cleared } = openTerminal();
  await print('ready');
  const before = cleared();
  for (let screens = 0; screens < 18; screens += 1) await print(`\x1b[H\x1b[50;1H${screens}`);
  expect(cleared()).toEqual(before);
  for (let screens = 0; screens < 6; screens += 1) await print(`\x1b[H\x1b[50;1H${screens}`);
  expect(cleared()).toEqual(before.map((count) => count + 1));
  terminal.dispose();
});

test('links are given up beyond a number that a screen never needs, but not the text', async () => {
  const { terminal, print } = openTerminal();
  const link = (target: string, text: string) => `\x1b]8;;${target}\x07${text}\x1b]8;;\x07`;
  await print(link(`https://long.test/${'x'.repeat(2048)}`, 'long'));
  expect(linkCount(terminal)).toBe(0);
  const links = Array.from({ length: 10_050 }, (_, index) => link(`https://a.test/${index}`, 'x'));
  await print(`\x1b[H${links.join('\x1b[H')}`);
  await jest.advanceTimersByTimeAsync(5_000);
  expect(linkCount(terminal)).toBe(10_000);
  expect(terminal.buffer.active.getLine(0)?.translateToString(true)).toBe('xong');
  await print('\x1b[2J');
  expect(linkCount(terminal)).toBe(0);
  terminal.dispose();
});
