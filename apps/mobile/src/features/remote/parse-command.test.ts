import { maxArguments, parseCommand, straightenQuotes } from './parse-command';

test.each([
  ['shell getprop ro.product.model', ['shell', 'getprop', 'ro.product.model']],
  ['adb shell id', ['shell', 'id']],
  ['  adb   shell\tid  ', ['shell', 'id']],
  ['shell echo adb logcat', ['shell', 'echo', 'adb', 'logcat']],
  ['shell "pm list packages | grep test"', ['shell', 'pm list packages | grep test']],
  ['shell \'echo "$HOME" \\n\'', ['shell', 'echo "$HOME" \\n']],
  ['shell "say \\"hi\\" \\$5 \\n"', ['shell', 'say "hi" $5 \\n']],
  ['shell echo a\\ b', ['shell', 'echo', 'a b']],
  ['shell echo "" end', ['shell', 'echo', '', 'end']],
  ['shell pre"mid dle"\'post\'', ['shell', 'premid dlepost']],
  ['shell echo a;b|c', ['shell', 'echo', 'a;b|c']],
])('%s is split like a shell does', (text, words) => {
  expect(parseCommand(text)).toEqual({ words });
});

test.each([
  ['', 'Enter a command, such as shell getprop.'],
  ['   ', 'Enter a command, such as shell getprop.'],
  ['adb', 'Enter a command, such as shell getprop.'],
  ['shell "echo hi', 'A quote is not closed.'],
  ["shell it's", 'A quote is not closed.'],
  ['shell "echo hi\\"', 'A quote is not closed.'],
  ['shell echo \\', 'The command ends with a backslash.'],
])('%s is refused with a reason', (text, problem) => {
  expect(parseCommand(text)).toEqual({ problem });
});

test('the most words the hub takes are sent, and one more is refused', () => {
  const most = Array.from({ length: maxArguments }, () => 'x');
  expect(parseCommand(most.join(' ')).words).toHaveLength(maxArguments);
  expect(parseCommand([...most, 'x'].join(' ')).problem).toMatch(/at most 64 words/);
});

test('quotes and dashes that a phone keyboard replaced are put back', () => {
  expect(straightenQuotes('shell \u201cecho \u2018a\u2019\u201d \u2014user 0')).toBe(
    'shell "echo \'a\'" --user 0',
  );
});
