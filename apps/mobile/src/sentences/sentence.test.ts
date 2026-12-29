import { sentence } from './sentence';

test.each([
  ['nothing answers there', 'Nothing answers there.'],
  ['  is it on? ', 'Is it on?'],
  ['macOS asks first', 'macOS asks first.'],
  ['tsynapse keeps its keys here', 'tsynapse keeps its keys here.'],
  ['энэ хавтас хаалттай', 'Энэ хавтас хаалттай.'],
])('%j becomes %j', (text, expected) => {
  expect(sentence(text)).toBe(expected);
});
