import { lastLines } from './last-lines';

test('the last lines of an output', () => {
  expect(lastLines('one\ntwo\nthree\n', 2)).toBe('two\nthree');
  expect(lastLines('one', 6)).toBe('one');
  expect(lastLines('', 6)).toBe('');
});

test('a line that is written again and again shows what was written last', () => {
  expect(lastLines('10 %\r20 %\r30 %', 6)).toBe('30 %');
  expect(lastLines('10 %\r20 %\r', 6)).toBe('20 %');
  expect(lastLines('one\r\ntwo\r\n', 6)).toBe('one\ntwo');
});
