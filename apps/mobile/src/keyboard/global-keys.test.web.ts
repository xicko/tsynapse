import { globalKeysLabel, globalKeysOf } from './global-keys';

const key = (code: string, held: Partial<KeyboardEvent> = {}) =>
  globalKeysOf({ code, altKey: false, ctrlKey: false, metaKey: false, shiftKey: false, ...held });

afterEach(() => jest.restoreAllMocks());

test('keys are written the way the desktop app reads them', () => {
  expect(key('KeyC', { shiftKey: true, metaKey: true })).toBe('Shift+Cmd+C');
  expect(key('Digit1', { ctrlKey: true, altKey: true })).toBe('Ctrl+Alt+1');
  expect(key('Space', { altKey: true })).toBe('Alt+Space');
});

test('a key that somebody types and a key that is only held are none', () => {
  expect(key('KeyC')).toBeUndefined();
  expect(key('KeyC', { shiftKey: true })).toBeUndefined();
  expect(key('AltLeft', { altKey: true })).toBeUndefined();
  expect(key('MetaRight', { metaKey: true })).toBeUndefined();
});

test.each([
  ['Macintosh; Intel Mac OS X 10_15_7', '⇧⌘C', '⌃⌥V'],
  ['Windows NT 10.0; Win64; x64', 'Shift+Win+C', 'Ctrl+Alt+V'],
])('on %s they are shown as usual there', (system, first, second) => {
  jest.spyOn(navigator, 'userAgent', 'get').mockReturnValue(system);
  expect(globalKeysLabel('Shift+Cmd+C')).toBe(first);
  expect(globalKeysLabel('Ctrl+Alt+V')).toBe(second);
});
