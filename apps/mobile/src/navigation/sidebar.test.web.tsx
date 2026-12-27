import { layOutAt } from '@/testing/browser-layout';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { until } from '@/testing/turns';

import { useHasSidebar } from './layout-store';
import { Sidebar } from './sidebar';

jest.mock('./use-live', () => ({ useLive: () => ({}) }));
jest.mock('./use-notices', () => ({ useNotices: () => ({}) }));
jest.mock('@/events/connection-watch', () => ({ useHubMissing: () => false }));
jest.mock('@/events/use-events-status', () => ({ useEventsStatus: () => 'open' }));
jest.mock('expo-router', () => ({ usePathname: () => '/devices', router: {} }));

const height = 800;

function Window() {
  return <Sidebar shown={useHasSidebar()} />;
}

const pages = () => document.querySelector('[role=navigation]');
const isLeaving = () => pages()?.closest('[aria-hidden=true]') !== null;

test('the sidebar slides out before it goes, and comes back', async () => {
  const remove = await drawInBrowser(<Window />, 700, height);
  expect(isLeaving()).toBe(false);

  await doing(() => layOutAt(699, height));
  expect(pages()).not.toBeNull();
  expect(isLeaving()).toBe(true);
  await until(() => pages() === null, 'The sidebar is still there');

  await doing(() => layOutAt(700, height));
  expect(pages()).not.toBeNull();
  expect(isLeaving()).toBe(false);
  await remove();
});
