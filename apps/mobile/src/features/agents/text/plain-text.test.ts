import { fold, revealHidden } from './plain-text';

test.each([
  ['a changed direction', 'ls \u202egnp.sh', String.raw`ls \u{202E}gnp.sh`],
  ['isolated text', '\u2066a\u2069', String.raw`\u{2066}a\u{2069}`],
  ['control characters', 'a\u0007b\u001b[2Kc\rd', String.raw`a\u{0007}b\u{001B}[2Kc\u{000D}d`],
  ['spaces that are not spaces', 'a\u00a0b\u3164c', String.raw`a\u{00A0}b\u{3164}c`],
  ['nothing between letters', 'pay\u200bpal\u00ad', String.raw`pay\u{200B}pal\u{00AD}`],
  ['hidden messages in tags', 'a\u{E0041}', String.raw`a\u{E0041}`],
  ['a broken character', 'a\ud800b', String.raw`a\u{D800}b`],
  ['a joiner without an emoji', 'a\u200db\ufe0f', String.raw`a\u{200D}b\u{FE0F}`],
  ['a joiner in an address', '192.0.2.1\u200d1', String.raw`192.0.2.1\u{200D}1`],
  ['a joiner between signs', '#\u200d* \u2192\u200d\u2192', String.raw`#\u{200D}* →\u{200D}→`],
  ['a style after a star', 'rm -rf /srv/*\ufe0f', String.raw`rm -rf /srv/*\u{FE0F}`],
  ['styles in a number', '1\ufe0f2\ufe0f', String.raw`1\u{FE0F}2\u{FE0F}`],
  ['a joiner after a keycap', '1\ufe0f\u200d🔥', String.raw`1\u{FE0F}\u{200D}🔥`],
])('%s becomes visible', (_, text, shown) => {
  expect(revealHidden(text)).toBe(shown);
});

test.each([
  ['lines and tabs', 'one\n\ttwo\n\n  three '],
  ['other scripts', 'né 東京 한국 Дом مرحبا'],
  ['emoji', '⚠\ufe0f 👩\u200d💻 👩🏽\u200d💻 1\ufe0f⃣ #\ufe0f⃣ ❤\ufe0f\u200d🔥 ↔\ufe0f'],
  ['markup, which is only text', '<img src="http://192.0.2.1/a.png"> [a](http://192.0.2.1)'],
])('%s stay as they are', (_, text) => {
  expect(revealHidden(text)).toBe(text);
});

test('a Windows line ending is a line ending', () => {
  expect(revealHidden('one\r\ntwo')).toBe('one\ntwo');
});

describe('folding', () => {
  const limit = { lines: 3, characters: 20 };

  test('short text is not folded', () => {
    expect(fold('a\nb\nc', limit)).toEqual({
      shown: 'a\nb\nc',
      hiddenLines: 0,
      hiddenCharacters: 0,
    });
    expect(fold('', limit)).toEqual({ shown: '', hiddenLines: 0, hiddenCharacters: 0 });
  });

  test('says how many lines are missing', () => {
    expect(fold('a\nb\nc\nd\ne', limit)).toEqual({
      shown: 'a\nb\nc',
      hiddenLines: 2,
      hiddenCharacters: 4,
    });
  });

  test('one endless line is folded by its characters', () => {
    expect(fold('x'.repeat(50), limit)).toEqual({
      shown: 'x'.repeat(20),
      hiddenLines: 0,
      hiddenCharacters: 30,
    });
  });

  test('a character is never cut in half', () => {
    expect(fold(`${'x'.repeat(19)}🔥🔥`, limit).shown).toBe('x'.repeat(19));
  });
});
