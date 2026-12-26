import { withoutMarks } from './marked-text';

test('what an agent wrote is shown as it wrote it', () => {
  expect(withoutMarks('> # Done\n> \n>\n> > a quote\n> Ask \\@someone, not me\\@here')).toBe(
    '# Done\n\n\n> a quote\nAsk @someone, not me\\@here',
  );
});

test('a text with one line that is not marked is not taken for the words of an agent', () => {
  expect(withoutMarks('> one\ntwo')).toBeUndefined();
});
