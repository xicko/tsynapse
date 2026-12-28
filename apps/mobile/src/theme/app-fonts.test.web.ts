import './use-app-fonts.web';

jest.mock('expo-asset', () => ({ Asset: { fromModule: () => ({ uri: '/font.woff2' }) } }));

const faces = document.getElementById('app-fonts')?.textContent.match(/@font-face\{[^}]*\}/g) ?? [];
const names = ['latin', 'cyrillic', 'rest'];
const files = faces.map((face, index) => ({
  name: names[index],
  spans: Array.from(face.matchAll(/U\+([0-9A-F]+)(?:-([0-9A-F]+))?/g), ([, first = '', last]) => [
    parseInt(first, 16),
    parseInt(last ?? first, 16),
  ]),
}));

function filesFor(text: string) {
  const codes = Array.from(text, (character) => character.codePointAt(0) ?? 0);
  return files
    .filter(({ spans }) =>
      codes.some((code) => spans.some(([first = 0, last = 0]) => first <= code && code <= last)),
    )
    .map(({ name }) => name);
}

test('a page loads only the files whose letters it shows', () => {
  expect(filesFor('Try again… “Desk” – 48 % → ⌘K ✓')).toEqual(['latin']);
  expect(filesFor('Төхөөрөмж үүсгэх, Ёс, Өнгө')).toEqual(['latin', 'cyrillic']);
  expect(filesFor('Łódź')).toEqual(['latin', 'rest']);
});

test('no letter is in two files', () => {
  const all = files.flatMap(({ spans }) => spans).sort(([one = 0], [other = 0]) => one - other);
  for (const [index, [first]] of all.entries()) {
    expect(first).toBeGreaterThan(all[index - 1]?.[1] ?? 0);
  }
});
