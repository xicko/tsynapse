import * as ui from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { StyleSheet, type ViewProps } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';
import { useThemeStore } from '@/theme/theme-store';

import { categories } from './catalog';
import { examplesOf } from './examples-of';
import { testIdOf } from './shelves';

const notShown: Readonly<Record<string, string>> = {
  AppErrorBoundary: 'the page of a crash, which ends everything around it',
  PageErrorBoundary: 'the same for one page, which leaves the others alone',
  DirectionProvider: 'says in which direction the page is read, and draws nothing',
  DropHint: 'only in a browser, while something is dragged over a part of the page',
  HearsFailures: 'hears which failures the parts below already show, and draws nothing',
  InSight: 'tells a part whether it is on the screen, and draws nothing',
  PrintedText: 'only what a command printed, with "Show more" of the package above it',
  RestsWhen: 'lets what moves inside rest, and draws nothing',
  RowClosed: 'a context for the row that is swiped away',
  ScrollbarHost: 'draws the scrollbars of the whole window',
  UnseenWhile: 'keeps what is hidden from being read or pressed, and draws nothing',
};

type Files = {
  readonly existsSync: (folder: string) => boolean;
  readonly readdirSync: (folder: string) => readonly string[];
  readonly readFileSync: (file: string, encoding: 'utf8') => string;
};

const { existsSync, readdirSync, readFileSync } = jest.requireActual<Files>('node:fs');
const functionsThatShow = ['confirm', 'menuTrigger', 'showMenu', 'showToast'];
const declared = /^export (?:function|class|const) ([A-Z]\w+)/gm;

const sources = () => (expect.getState().testPath ?? '').replace(/features.gallery.+$/, '');
const folderOf = (family: string) => `${sources()}../../../packages/ui/src/${family}`;

function componentsIn(folder: string): readonly string[] {
  if (!existsSync(folder)) return [];
  return readdirSync(folder)
    .filter((name) => name.endsWith('.tsx') && !name.includes('.test.'))
    .flatMap((name) =>
      Array.from(
        readFileSync(`${folder}/${name}`, 'utf8').matchAll(declared),
        ([, component = '']) => component,
      ),
    );
}

const componentsOfThePackage = Object.keys(ui).filter(
  (name) => /^[A-Z]/.test(name) || functionsThatShow.includes(name),
);

const shared = categories
  .flatMap(({ id, components }) => components.map((component) => ({ id, ...component })))
  .filter(({ of }) => of === undefined);
const shownNames = shared.flatMap(({ name, also = [] }) => [name, ...also]);
const foldersWithStates = ['choices', 'content', 'dates', 'fields', 'popover', 'show'];

const hub = installFakeHub();

beforeEach(() => hub.answer('get', '/devices', { items: [] }));
afterEach(restoreWindow);

test('every shared component is in one category, or it is said why not', () => {
  const ofTheApp = componentsIn(`${sources()}components`);
  const ofFolders = foldersWithStates.flatMap((folder) => componentsIn(folderOf(folder)));
  expect(ofFolders).toContain('Switch');
  const all = [...componentsOfThePackage, ...ofTheApp, ...ofFolders];
  expect(all.length).toBeGreaterThan(40);
  expect(all.filter((name) => !shownNames.includes(name) && !(name in notShown))).toEqual([]);
  expect([...shownNames, ...Object.keys(notShown)].filter((name) => !all.includes(name))).toEqual(
    [],
  );
  const names = categories.flatMap(({ components }) => components.map(({ name }) => name));
  expect(new Set(names).size).toBe(names.length);
  expect(new Set(shownNames).size).toBe(shownNames.length);
});

test('a component of its own file says how it looks off, busy, wrong and empty', async () => {
  const wanted = foldersWithStates.flatMap((folder) => componentsIn(folderOf(folder)));
  const listed = await Promise.all(
    shared.map(async ({ id, name }) => ({ name, ...(await examplesOf[id].load()).examples[name] })),
  );
  expect(
    listed.filter(({ name, states }) => wanted.includes(name) && !states).map(({ name }) => name),
  ).toEqual([]);
});

const leastTarget = 48;

function heightsToHit({ style, hitSlop }: ViewProps): readonly number[] {
  const { height, minHeight } = StyleSheet.flatten(style) ?? {};
  const drawn = typeof height === 'number' ? height : minHeight;
  return typeof drawn === 'number' ? [drawn + 2 * (typeof hitSlop === 'number' ? hitSlop : 0)] : [];
}

const tooSmall = () =>
  (['button', 'tab', 'slider'] as const)
    .flatMap((role) => screen.queryAllByRole(role))
    .flatMap(({ props }) => heightsToHit(props))
    .filter((height) => height < leastTarget);

const usualBar = 'data=usual&theme=system&direction=ltr';
const amount = (name: string) => screen.getByRole('radio', { name });
const button = (name: RegExp) => screen.getByRole('button', { name });

test.each(categories)(
  '$title can be drawn with all data and from both sides, and a finger finds 48 dp',
  async ({ id, components }) => {
    await openApp(hub, `/settings/components/${id}?${usualBar}`);
    const [first] = components;
    expect(await screen.findByTestId(testIdOf(first?.name ?? ''))).toBeOnTheScreen();
    expect(tooSmall()).toEqual([]);
    for (const name of ['Small', 'A lot', 'Breaking']) {
      fireEvent.press(amount(name));
      await waitFor(() => expect(amount(name)).toBeChecked());
      expect(screen.getAllByTestId(/^shelf-/)).toHaveLength(components.length);
    }
    fireEvent.press(button(/^Direction: left to right/));
    expect(
      await screen.findByRole('button', { name: /^Direction: right to left/ }),
    ).toBeOnTheScreen();
    expect(screen.getAllByTestId(/^shelf-/)).toHaveLength(components.length);
  },
);

test('the bar keeps its choice for the next category, and changes neither the app nor the hub', async () => {
  const before = useThemeStore.getState();
  await openApp(hub, `/settings/components/movement?${usualBar}`);
  await screen.findByTestId(testIdOf('Reveal'));
  const asked = new Set(hub.requests.map(({ path }) => path));
  fireEvent.press(amount('Small'));
  await waitFor(() => expect(amount('Small')).toBeChecked());
  fireEvent.press(button(/^Theme: as the system/));
  expect(await screen.findByRole('button', { name: /^Theme: light/ })).toBeOnTheScreen();
  fireEvent.press(button(/^Back$/));
  fireEvent.press(await screen.findByRole('button', { name: /^Text and marks/ }));
  await screen.findByTestId(testIdOf('Badge'));
  expect(amount('Small')).toBeChecked();
  expect(button(/^Theme: light/)).toBeOnTheScreen();
  expect(useThemeStore.getState()).toBe(before);
  expect(new Set(hub.requests.map(({ path }) => path))).toEqual(asked);
});

test('the keys of a keyboard reach on a phone whatever can be pressed', async () => {
  await openApp(hub, '/settings/components');
  await screen.findByTestId('specimen-Button-all');
  const parts = (['button', 'tab', 'switch', 'checkbox', 'radio'] as const).flatMap((role) =>
    screen.getAllByRole(role),
  );
  expect(parts.length).toBeGreaterThan(100);
  const isDeaf = ({ props }: (typeof parts)[number]) =>
    props['focusable'] !== true && props['aria-disabled'] !== true;
  expect(parts.filter(isDeaf).map(({ props }) => props['aria-label'] as unknown)).toEqual([]);
});

test('the bar changes the data, the theme and the direction of this page only, without the hub', async () => {
  const before = useThemeStore.getState();
  const app = await openApp(hub, '/settings/components');
  fireEvent.changeText(await screen.findByRole('searchbox'), typed);
  const [first] = await screen.findAllByRole('button', { name: new RegExp(`^${name}`) });
  if (first) fireEvent.press(first);
  await waitFor(() =>
    expect(app.getPathnameWithParams()).toBe(`/settings/components/${category}?view=${name}`),
  );
  expect(await screen.findByTestId(testIdOf(name))).toBeOnTheScreen();
});

test('a search without an answer says so', async () => {
  await openApp(hub, '/settings/components');
  fireEvent.changeText(await screen.findByRole('searchbox'), 'xylophone');
  expect(await screen.findByText('Nothing found')).toBeOnTheScreen();
});

test('a wide window opens the category beside the list, also from a link', async () => {
  resizeWindow(1280);
  const app = await openApp(hub, '/settings/components/sheets?view=Popover');
  expect(await screen.findByTestId(testIdOf('Popover'))).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/settings/components');
  expect(app.getSearchParams()).toMatchObject({ show: 'sheets', view: 'Popover' });
  fireEvent.press(button(/^Movement/));
  expect(await screen.findByTestId(testIdOf('Reveal'))).toBeOnTheScreen();
  expect(screen.queryByTestId(testIdOf('Popover'))).toBeNull();
  expect(app.getSearchParams()['show']).toBe('movement');
  expect(app.getSearchParams()['view']).toBeUndefined();
});

test('a link to a category that is gone leads to all of them', async () => {
  const app = await openApp(hub, '/settings/components/specimens');
  fireEvent.press(await screen.findByRole('button', { name: 'Show all components' }));
  await waitFor(() => expect(app.getPathname()).toBe('/settings/components'));
  expect(await screen.findByRole('button', { name: /^Movement/ })).toBeOnTheScreen();
});
