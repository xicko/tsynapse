import { ExpoRoot, router, Tabs } from 'expo-router';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { inPageFrame } from './page-frame';

jest.mock('@/events/connection-line', () => ({ ConnectionLine: () => null }));
jest.mock('@/page/new-page-line', () => ({ NewPageLine: () => null }));
jest.mock('@/features/agents/approvals/request-line', () => ({ RequestLine: () => null }));

function TwoTabs() {
  return (
    <Tabs screenLayout={inPageFrame}>
      <Tabs.Screen name="devices" />
      <Tabs.Screen name="storage" />
    </Tabs>
  );
}

const pages: Record<string, unknown> = {
  './_layout.tsx': { default: TwoTabs },
  './devices.tsx': { default: () => <p>All devices</p> },
  './storage.tsx': { default: () => <p>All files</p> },
};
const context = Object.assign((name: string) => pages[name], {
  id: 'pages',
  keys: () => Object.keys(pages),
  resolve: (name: string) => name,
});

function isDrawn(text: string): boolean | undefined {
  const page = [...document.querySelectorAll('p')].find(({ textContent }) => textContent === text);
  return page && getComputedStyle(page).visibility !== 'hidden';
}

test('a tab that is not shown is not drawn, but stays as it was', async () => {
  const remove = await drawInBrowser(<ExpoRoot context={context} location="/devices" />);
  expect(isDrawn('All devices')).toBe(true);

  await doing(() => router.navigate('/storage'));
  expect(isDrawn('All files')).toBe(true);
  expect(isDrawn('All devices')).toBe(false);

  await doing(() => router.navigate('/devices'));
  expect(isDrawn('All files')).toBe(false);
  expect(isDrawn('All devices')).toBe(true);
  await remove();
});
