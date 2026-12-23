import { isOneCharacter, keySequence, withModifiers, type SpecialKey } from './key-sequence';

const plain = { ctrl: false, alt: false, shift: false };

describe('a special key', () => {
  test.each<[SpecialKey, string, string]>([
    ['escape', '\x1b', '\x1b'],
    ['tab', '\t', '\t'],
    ['up', '\x1b[A', '\x1bOA'],
    ['down', '\x1b[B', '\x1bOB'],
    ['right', '\x1b[C', '\x1bOC'],
    ['left', '\x1b[D', '\x1bOD'],
    ['home', '\x1b[H', '\x1bOH'],
    ['end', '\x1b[F', '\x1bOF'],
    ['pageUp', '\x1b[5~', '\x1b[5~'],
    ['pageDown', '\x1b[6~', '\x1b[6~'],
  ])('%s follows the cursor mode of the program', (key, normal, application) => {
    expect(keySequence(key, plain, false)).toBe(normal);
    expect(keySequence(key, plain, true)).toBe(application);
  });

  test.each<[SpecialKey, Partial<typeof plain>, string]>([
    ['left', { ctrl: true }, '\x1b[1;5D'],
    ['right', { alt: true }, '\x1b[1;3C'],
    ['up', { ctrl: true, alt: true }, '\x1b[1;7A'],
    ['end', { shift: true }, '\x1b[1;2F'],
    ['pageDown', { ctrl: true }, '\x1b[6;5~'],
    ['tab', { shift: true }, '\x1b[Z'],
    ['tab', { alt: true }, '\x1b\t'],
    ['escape', { alt: true }, '\x1b\x1b'],
  ])('%s carries %j', (key, held, expected) => {
    expect(keySequence(key, { ...plain, ...held }, true)).toBe(expected);
  });
});

describe('a character', () => {
  test.each([
    ['c', '\x03'],
    ['C', '\x03'],
    ['[', '\x1b'],
    ['@', '\x00'],
    [' ', '\x00'],
    ['/', '\x1f'],
    ['?', '\x7f'],
    ['1', '1'],
    ['é', 'é'],
  ])('%j with Ctrl is %j', (typed, expected) => {
    expect(withModifiers(typed, { ctrl: true, alt: false })).toBe(expected);
  });

  test('with Alt follows an escape, also with Ctrl', () => {
    expect(withModifiers('b', { ctrl: false, alt: true })).toBe('\x1bb');
    expect(withModifiers('b', { ctrl: true, alt: true })).toBe('\x1b\x02');
  });

  test('stays what it is without a modifier', () => {
    expect(withModifiers('c', { ctrl: false, alt: false })).toBe('c');
  });

  test('is one code point, so that a whole word is never changed', () => {
    expect(['a', '😀', '', 'ab'].map(isOneCharacter)).toEqual([true, true, false, false]);
    expect(withModifiers('word', { ctrl: true, alt: true })).toBe('word');
  });
});
