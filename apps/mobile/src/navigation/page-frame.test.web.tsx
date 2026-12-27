import { Text, useAwake } from '@tsynapse/ui';
import { ExpoRoot, router, Tabs } from 'expo-router';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { inPageFrame } from './page-frame';
import { useTabScenes } from './use-tab-scenes';

jest.mock('@/events/connection-line', () => ({ ConnectionLine: () => null }));
jest.mock('@/page/new-page-line', () => ({ NewPageLine: () => null }));
jest.mock('@/features/agents/approvals/request-line', () => ({ RequestLine: () => null }));

function TwoTabs() {
  const { hearTabs, sceneOf } = useTabScenes();
  return (
    <Tabs
      screenLayout={inPageFrame}
      screenListeners={hearTabs}
      screenOptions={(tab) => ({ sceneStyle: sceneOf(tab) })}
    >
      <Tabs.Screen name="devices" options={{ title: 'Devices' }} />
      <Tabs.Screen name="storage" options={{ title: 'Files' }} />
    </Tabs>
  );
}

function Page({ children }: { readonly children: string }) {
  return <p data-awake={useAwake()}>{children}</p>;
}

const pages: Record<string, unknown> = {
  './_layout.tsx': { default: TwoTabs },
  './devices.tsx': { default: () => <Page>All devices</Page> },
  './storage.tsx': { default: () => <Page>All files</Page> },
};
const context = Object.assign((name: string) => pages[name], {
  id: 'pages',
  keys: () => Object.keys(pages),
  resolve: (name: string) => name,
});

function pageOf(text: string): HTMLElement | undefined {
  return [...document.querySelectorAll('p')].find(({ textContent }) => textContent === text);
}

function isDrawn(text: string): boolean | undefined {
  const page = pageOf(text);
  return page && getComputedStyle(page).visibility !== 'hidden';
}

const drawnHeaders = () =>
  [...document.querySelectorAll('h1')]
    .filter((title) => getComputedStyle(title).visibility !== 'hidden')
    .map(({ textContent }) => textContent);

const isAwake = (text: string) => pageOf(text)?.dataset['awake'] === 'true';

test('a tab that is not shown is not drawn and rests, but stays as it was', async () => {
  const remove = await drawInBrowser(<ExpoRoot context={context} location="/devices" />);
  expect(isDrawn('All devices')).toBe(true);

  await doing(() => router.navigate('/storage'));
  expect(isDrawn('All files')).toBe(true);
  expect(isDrawn('All devices')).toBe(false);
  expect(drawnHeaders()).toEqual(['Files']);
  expect([isAwake('All files'), isAwake('All devices')]).toEqual([true, false]);

  await doing(() => router.navigate('/devices'));
  expect(isDrawn('All files')).toBe(false);
  expect(isDrawn('All devices')).toBe(true);
  expect(isAwake('All devices')).toBe(true);
  await remove();
});

test('the window has the name of the page that is shown', async () => {
  const remove = await drawInBrowser(<ExpoRoot context={context} location="/devices" />);
  expect(document.title).toBe('Devices · tsynapse');

  await doing(() => router.navigate('/storage'));
  expect(document.title).toBe('Files · tsynapse');

  await doing(() => router.navigate('/devices'));
  expect(document.title).toBe('Devices · tsynapse');
  await remove();
});

test('a heading in a page stands below the title of the page', async () => {
  const remove = await drawInBrowser(<Text role="heading">This week</Text>);
  expect(document.querySelector('[role=heading]')?.getAttribute('aria-level')).toBe('2');
  await remove();
});
