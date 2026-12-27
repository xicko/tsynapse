import * as ui from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { StyleSheet, type ViewProps } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { useThemeStore } from '@/theme/theme-store';

import { families } from './families';
import { testIdOf } from './shelves';
import { specimenGroups } from './specimen-groups';

const notShown: Readonly<Record<string, string>> = {
  AppErrorBoundary: 'the page of a crash, which ends everything around it',
  PageErrorBoundary: 'the same for one page, which leaves the others alone',
  DirectionProvider: 'says in which direction the page is read, and draws nothing',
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

const shownNames = specimenGroups
  .flatMap(({ specimens }) => specimens)
  .filter(({ of }) => of === undefined)
  .flatMap(({ name, also = [] }) => [name, ...also]);

const hub = installFakeHub();

beforeEach(() => hub.answer('get', '/devices', { items: [] }));

test('every shared component is in the gallery, or it is said why not', () => {
  const ofTheApp = componentsIn(`${sources()}components`);
  const ofFamilies = families.flatMap(({ folder }) => componentsIn(folderOf(folder)));
  expect(ofFamilies).toContain('Switch');
  const all = [...componentsOfThePackage, ...ofTheApp, ...ofFamilies];
  expect(all.length).toBeGreaterThan(40);
  expect(all.filter((name) => !shownNames.includes(name) && !(name in notShown))).toEqual([]);
  expect([...shownNames, ...Object.keys(notShown)].filter((name) => !all.includes(name))).toEqual(
    [],
  );
  expect(new Set(shownNames).size).toBe(shownNames.length);
});

test.each(['data=small', 'data=usual', 'data=lots', 'data=breaking', 'direction=rtl'])(
  'all of them can be drawn with %s',
  async (address) => {
    await openApp(hub, `/settings/components?${address}`);
    expect(await screen.findByTestId('specimen-Button-all')).toBeOnTheScreen();
    for (const { specimens } of specimenGroups) {
      for (const specimen of specimens) {
        expect(screen.getByTestId(testIdOf(specimen))).toBeOnTheScreen();
      }
    }
  },
);

const leastTarget = 48;

function heightsToHit({ style, hitSlop }: ViewProps): readonly number[] {
  const { height, minHeight } = StyleSheet.flatten(style) ?? {};
  const drawn = typeof height === 'number' ? height : minHeight;
  return typeof drawn === 'number' ? [drawn + 2 * (typeof hitSlop === 'number' ? hitSlop : 0)] : [];
}

test('a finger finds 48 dp wherever something can be pressed or moved', async () => {
  await openApp(hub, '/settings/components');
  await screen.findByTestId('specimen-Button-all');
  const heights = (['button', 'tab', 'slider'] as const)
    .flatMap((role) => screen.getAllByRole(role))
    .flatMap(({ props }) => heightsToHit(props));
  expect(heights.length).toBeGreaterThan(100);
  expect(heights.filter((height) => height < leastTarget)).toEqual([]);
});

test('the bar changes the data, the theme and the direction of this page only, without the hub', async () => {
  const before = useThemeStore.getState();
  const app = await openApp(hub, '/settings/components');
  const small = await screen.findByRole('radio', { name: 'Small' });
  const asked = hub.requests.length;
  expect(screen.getByRole('radio', { name: 'Usual' })).toBeChecked();
  fireEvent.press(small);
  await waitFor(() => expect(screen.getByRole('radio', { name: 'Small' })).toBeChecked());
  fireEvent.press(screen.getByRole('button', { name: /^Theme: as the system/ }));
  expect(await screen.findByRole('button', { name: /^Theme: light/ })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Direction: left to right/ }));
  expect(
    await screen.findByRole('button', { name: /^Direction: right to left/ }),
  ).toBeOnTheScreen();
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({ data: 'small', theme: 'light', direction: 'rtl' }),
  );
  expect(useThemeStore.getState()).toBe(before);
  expect(hub.requests).toHaveLength(asked);
});
