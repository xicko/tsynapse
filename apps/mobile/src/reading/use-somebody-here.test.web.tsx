import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { awayAfter } from './signs-of-somebody';
import { useSomebodyHere } from './use-somebody-here.web';

function Page() {
  return <output>{useSomebodyHere() ? 'read' : 'alone'}</output>;
}

const happens = (sign: string) => doing(() => window.dispatchEvent(new Event(sign)));
const page = () => document.querySelector('output')?.textContent;

test('a page is only read while somebody uses it', async () => {
  const setTimer = jest.spyOn(window, 'setTimeout');
  const close = await drawInBrowser(<Page />);
  expect(page()).toBe('alone');
  await happens('pointermove');
  expect(page()).toBe('read');
  const [leave] = setTimer.mock.calls.find(([, wait]) => wait === awayAfter) ?? [];
  await doing(() => (leave as () => void)());
  expect(page()).toBe('alone');
  await happens('focus');
  expect(page()).toBe('read');
  await happens('blur');
  expect(page()).toBe('alone');
  await close();
});
