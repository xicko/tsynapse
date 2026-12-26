import { offeredBy } from './offered';

const offer = (text: unknown) => ({ page: 'reply', text });

test('a text is taken from the web and from the phone', () => {
  expect(offeredBy(offer('A: yes'))).toBe('A: yes');
  expect(offeredBy(JSON.stringify(offer('A: yes')))).toBe('A: yes');
});

test.each([
  ['nothing', undefined],
  ['no JSON', '{"page":'],
  ['another message', { page: 'other', text: 'x' }],
  ['no text', offer({ toString: 'x' })],
  ['only spaces and hidden characters', offer(' \u200b\n\u202e ')],
])('%s is no offer', (_, said) => expect(offeredBy(said)).toBeUndefined());

test('what the owner could not see is left out', () => {
  const tag = String.fromCodePoint(0xe0041);
  expect(offeredBy(offer(`one\u202e two\u200b${tag}\r\nthree\u00a0four\u0007 👩‍💻`))).toBe(
    'one two\nthree four 👩‍💻',
  );
});

test('a very long text is cut, also when each of its letters is written as a number', () => {
  expect(offeredBy(offer('a'.repeat(30_000)))).toHaveLength(20_000);
  const spelled = `{"page":"reply","text":"${String.raw`\u0416`.repeat(20_000)}"}`;
  expect(offeredBy(spelled)).toBe('Ж'.repeat(20_000));
});

test('a message that is too long is not even read', () => {
  const read = jest.spyOn(JSON, 'parse');
  expect(offeredBy(JSON.stringify(offer('a'.repeat(200_000))))).toBeUndefined();
  expect(read).not.toHaveBeenCalled();
  read.mockRestore();
});
