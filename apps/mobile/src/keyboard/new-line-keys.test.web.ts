import { newLineInText, newLineWhereEnterSends } from './new-line-keys';

const usual = navigator.userAgent;
const showAs = (userAgent: string) =>
  Object.defineProperty(navigator, 'userAgent', { value: userAgent, configurable: true });

afterEach(() => {
  showAs(usual);
  Reflect.deleteProperty(globalThis, 'isTauri');
});

test('in a browser beside macOS Ctrl+J stays with the downloads', () => {
  showAs('Mozilla/5.0 (X11; Linux x86_64)');
  expect(newLineWhereEnterSends().ways).toEqual([['Shift', 'Enter']]);
  expect(newLineInText().ways).toEqual([['Enter']]);
});

test('the desktop app and a Mac have Ctrl+J, too', () => {
  showAs('Mozilla/5.0 (X11; Linux x86_64)');
  Reflect.set(globalThis, 'isTauri', true);
  expect(newLineWhereEnterSends().ways).toEqual([
    ['Shift', 'Enter'],
    ['Ctrl', 'J'],
  ]);
  showAs('Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)');
  Reflect.deleteProperty(globalThis, 'isTauri');
  expect(newLineWhereEnterSends().ways).toEqual([
    ['⇧', '↵'],
    ['⌃', 'J'],
  ]);
});
