import { arrangeTabs, touchTarget, widestPlace, type Arrangement } from './arrange-tabs';

type Named = { readonly name: string };

const items = (...names: readonly string[]) => names.map((name) => ({ name }));
const daily = items('devices', 'notifications', 'agents', 'message', 'storage');
const others = items('terminal', 'shell', 'crons');
const firstToLeave = ['storage', 'message'];
const namesOf = (named: readonly Named[]) => named.map(({ name }) => name);
const shownIn = ({ places }: Arrangement<Named>) => namesOf(places.map(({ item }) => item));
const usualLabel = (scale: number) => (name: string) => name.length * 5 * scale + 4;

function arrange(screen: number, scale = 1) {
  const space = { width: screen - 8, labelWidth: usualLabel(scale), moreWidth: 65 * scale };
  return arrangeTabs<Named>(daily, others, firstToLeave, space);
}

const widthOf = ({ places, moreWidth }: Arrangement<Named>) =>
  places.reduce((total, { width }) => total + width, moreWidth);

describe.each([320, 360, 375, 390, 412, 430, 600, 768, 1280])('on %i pixels', (screen) => {
  test.each([1, 1.3, 1.6, 2])('text at %f times its size', (scale) => {
    const arranged = arrange(screen, scale);
    expect(shownIn(arranged)).toEqual(
      expect.arrayContaining(['devices', 'notifications', 'agents']),
    );
    expect([...shownIn(arranged), ...namesOf(arranged.behindMore)].sort()).toEqual(
      namesOf([...daily, ...others]).sort(),
    );
    for (const width of [...arranged.places.map((place) => place.width), arranged.moreWidth]) {
      expect(width).toBeGreaterThanOrEqual(touchTarget);
      expect(width).toBeLessThanOrEqual(widestPlace);
    }
    expect(widthOf(arranged)).toBeLessThanOrEqual(screen - 8);
  });
});

test.each([320, 360, 390, 430])('a phone of %i pixels has the daily pages', (screen) => {
  const arranged = arrange(screen);
  expect(shownIn(arranged)).toEqual(namesOf(daily));
  expect(namesOf(arranged.behindMore)).toEqual(namesOf(others));
});

test('a wide window has every page', () => {
  expect(arrange(768).behindMore).toEqual([]);
});

test('large text sends the files away first and then the notes', () => {
  expect(shownIn(arrange(320, 1.2))).toEqual(['devices', 'notifications', 'agents', 'message']);
  expect(shownIn(arrange(320, 1.6))).toEqual(['devices', 'notifications', 'agents']);
  expect(namesOf(arrange(320, 1.6).behindMore)).toEqual(namesOf([...daily.slice(3), ...others]));
});

test('every label that fits gets its whole width', () => {
  const { places } = arrange(390);
  for (const { item, width } of places)
    expect(width).toBeGreaterThanOrEqual(Math.floor(usualLabel(1)(item.name)));
});
