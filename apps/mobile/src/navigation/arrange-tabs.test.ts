import { arrangeTabs, roomyGap, tightGap, touchTarget, type Arrangement } from './arrange-tabs';
import { tabs } from './tabs';

type Named = { readonly name: string };

const sidePadding = 24;
const usualLabel = 66;
const eight: readonly Named[] = [
  'devices',
  'notifications',
  'app-control',
  'agents',
  'shell',
  'message',
  'storage',
  'crons',
].map((name) => ({ name }));
const nine = [...eight.slice(0, 5), { name: 'terminal' }, ...eight.slice(5)];
const twelve = [...nine, { name: 'tenth' }, { name: 'eleventh' }, { name: 'twelfth' }];

const namesOf = (items: readonly Named[]) => items.map(({ name }) => name);

function neededWidth({ shown, behindMore, roomy }: Arrangement<Named>, labelWidth: number) {
  const items = shown.length + (behindMore.length > 0 ? 1 : 0);
  const gap = roomy ? roomyGap : tightGap;
  return Math.max(touchTarget, labelWidth) + (items - 1) * (touchTarget + gap);
}

function placesThatDiffer(first: readonly Named[], second: readonly Named[]) {
  return first.flatMap(({ name }, place) => (name === second[place]?.name ? [] : [place]));
}

describe.each([
  ['8 tabs', eight],
  ['9 tabs', nine],
  ['12 tabs', twelve],
  ['the tabs of the app', tabs as readonly Named[]],
])('with %s', (_, all) => {
  describe.each([320, 360, 375, 390, 412, 430, 600, 768, 1280])('on %i pixels', (screen) => {
    test.each([40, usualLabel, 85, 129, 161])('a label of %i pixels fits on each page', (label) => {
      const space = { width: screen - sidePadding, labelWidth: label };
      const start = arrangeTabs(all, all[0]?.name, space);
      for (const { name } of all) {
        const arranged = arrangeTabs(all, name, space);
        const { shown, behindMore } = arranged;
        expect(namesOf(shown)).toContain(name);
        expect(namesOf(shown)).toContain('agents');
        expect(neededWidth(arranged, label)).toBeLessThanOrEqual(space.width);
        expect(namesOf([...shown, ...behindMore]).sort()).toEqual(namesOf(all).sort());
        expect(behindMore).not.toHaveLength(1);
        expect(shown).toHaveLength(start.shown.length);
        expect(placesThatDiffer(start.shown, shown).length).toBeLessThanOrEqual(1);
      }
    });
  });
});

test.each([
  ['devices', ['devices', 'notifications', 'app-control', 'agents', 'shell']],
  ['shell', ['devices', 'notifications', 'app-control', 'agents', 'shell']],
  ['crons', ['devices', 'notifications', 'app-control', 'agents', 'crons']],
])('a phone of 390 pixels on %s shows five tabs', (open, expected) => {
  const { shown } = arrangeTabs(eight, open, { width: 366, labelWidth: usualLabel });
  expect(namesOf(shown)).toEqual(expected);
});

test('what is behind More keeps the order of the tabs', () => {
  const { behindMore } = arrangeTabs(nine, 'message', { width: 296, labelWidth: usualLabel });
  expect(namesOf(behindMore)).toEqual(['app-control', 'shell', 'terminal', 'storage', 'crons']);
});

test.each(['devices', 'agents', 'crons'])(
  'when nothing fits, %s, the agents and More are still there',
  (open) => {
    const { shown, behindMore } = arrangeTabs(nine, open, { width: 60, labelWidth: 300 });
    expect(namesOf(shown)).toEqual(expect.arrayContaining([open, 'agents']));
    expect(shown).toHaveLength(2);
    expect(behindMore).toHaveLength(7);
  },
);

test('a page without a tab takes no place', () => {
  const space = { width: 366, labelWidth: usualLabel };
  const { shown } = arrangeTabs(eight, 'elsewhere', space);
  expect(shown).toEqual(arrangeTabs(eight, 'devices', space).shown);
});

test('the wide gap is used only while every tab fits with it', () => {
  const roomyWidth = usualLabel + 7 * (touchTarget + roomyGap);
  const at = (width: number) => arrangeTabs(eight, 'crons', { width, labelWidth: usualLabel });
  expect(at(roomyWidth)).toMatchObject({ roomy: true, behindMore: [] });
  expect(at(roomyWidth - 1)).toMatchObject({ roomy: false, behindMore: [] });
});
