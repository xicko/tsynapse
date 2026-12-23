import { guardCharacter, guardLength, textChange } from './text-change';

const guard = guardCharacter.repeat(4);
const at = (value: string, caret = value.length) => ({ value, caret });

test.each([
  ['nothing', `${guard}ls`, at(`${guard}ls`), 0, ''],
  ['a letter', guard, at(`${guard}l`), 0, 'l'],
  ['a letter before others', `${guard}ls`, at(`${guard}las`, 6), 0, 'a'],
  ['an erased letter', `${guard}ls`, at(`${guard}l`), 1, ''],
  ['an erased word', `${guard}cd src`, at(`${guard}cd `), 3, ''],
  ['a corrected word', `${guard}ro`, at(`${guard}to `), 2, 'to '],
  ['an erase with nothing typed', guard, at(guard.slice(1)), 1, ''],
  ['a cleared field', `${guard}ls`, at(''), 2, ''],
  ['another picture', `${guard}😀`, at(`${guard}😁`), 1, '😁'],
])('%s', (_, before, after, removed, inserted) => {
  expect(textChange(before, after)).toEqual({ removed, inserted });
});

test('only the start of the text counts as the guard', () => {
  expect(guardLength(`${guard}a${guard}`)).toBe(4);
});
