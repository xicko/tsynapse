import * as ui from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { useThemeStore } from '@/theme/theme-store';

import { testIdOf } from './gallery-screen';
import { specimenGroups } from './specimen-groups';

const notShown: Readonly<Record<string, string>> = {
  AppErrorBoundary: 'the page of a crash, which ends everything around it',
  PageErrorBoundary: 'the same for one page, which leaves the others alone',
  InSight: 'tells a part whether it is on the screen, and draws nothing',
  RestsWhen: 'lets what moves inside rest, and draws nothing',
  RowClosed: 'a context for the row that is swiped away',
  ScrollbarHost: 'draws the scrollbars of the whole window',
};

type Files = {
  readonly readdirSync: (folder: string) => readonly string[];
  readonly readFileSync: (file: string, encoding: 'utf8') => string;
};

const { readdirSync, readFileSync } = jest.requireActual<Files>('node:fs');
const functionsThatShow = ['confirm', 'menuTrigger', 'showMenu', 'showToast'];
const declared = /^export (?:function|class|const) ([A-Z]\w+)/gm;

function componentsOfTheApp(): readonly string[] {
  const folder = (expect.getState().testPath ?? '').replace(/features.gallery.+$/, 'components');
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
  const all = [...componentsOfThePackage, ...componentsOfTheApp()];
  expect(all.length).toBeGreaterThan(40);
  expect(all.filter((name) => !shownNames.includes(name) && !(name in notShown))).toEqual([]);
  expect([...shownNames, ...Object.keys(notShown)].filter((name) => !all.includes(name))).toEqual(
    [],
  );
  expect(new Set(shownNames).size).toBe(shownNames.length);
});

test.each(['small', 'usual', 'lots', 'breaking'])(
  'all of them can be drawn with this much data: %s',
  async (amount) => {
    await openApp(hub, `/settings/components?data=${amount}`);
    expect(await screen.findByTestId('specimen-Button-all')).toBeOnTheScreen();
    for (const { specimens } of specimenGroups) {
      for (const specimen of specimens) {
        expect(screen.getByTestId(testIdOf(specimen))).toBeOnTheScreen();
      }
    }
  },
);

test('the bar changes the data and the theme of this page only, without the hub', async () => {
  const before = useThemeStore.getState();
  const app = await openApp(hub, '/settings/components');
  const small = await screen.findByRole('radio', { name: 'Small' });
  const asked = hub.requests.length;
  expect(screen.getByRole('radio', { name: 'Usual' })).toBeChecked();
  fireEvent.press(small);
  await waitFor(() => expect(screen.getByRole('radio', { name: 'Small' })).toBeChecked());
  fireEvent.press(screen.getByRole('button', { name: /^Theme: as the system/ }));
  expect(await screen.findByRole('button', { name: /^Theme: light/ })).toBeOnTheScreen();
  await waitFor(() => expect(app.getSearchParams()).toEqual({ data: 'small', theme: 'light' }));
  expect(useThemeStore.getState()).toBe(before);
  expect(hub.requests).toHaveLength(asked);
});
