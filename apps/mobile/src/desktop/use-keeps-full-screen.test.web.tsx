import { TextInput } from 'react-native';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { useKeepsFullScreen } from './use-keeps-full-screen';

function Page({ inApp }: { readonly inApp: boolean }) {
  useKeepsFullScreen(inApp);
  return <TextInput aria-label="Message" />;
}

async function press(key: string, target: Element = document.body) {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
  await doing(() => target.dispatchEvent(event));
  return event.defaultPrevented;
}

const field = () => document.querySelector('[aria-label="Message"]') ?? document.body;

test('Escape does not reach the full screen of the Mac, on the page or in a field', async () => {
  const remove = await drawInBrowser(<Page inApp />);
  expect(await press('Escape')).toBe(true);
  expect(await press('Escape', field())).toBe(true);
  expect(await press('a', field())).toBe(false);
  await remove();
  expect(await press('Escape')).toBe(false);
});

test('the other listeners for Escape see a key that nobody used yet', async () => {
  const remove = await drawInBrowser(<Page inApp />);
  const seen: boolean[] = [];
  const look = (event: Event) => seen.push(event.defaultPrevented);
  window.addEventListener('keydown', look);
  await press('Escape');
  window.removeEventListener('keydown', look);
  expect(seen).toEqual([false]);
  await remove();
});

test('a browser keeps its own Escape', async () => {
  const remove = await drawInBrowser(<Page inApp={false} />);
  expect(await press('Escape')).toBe(false);
  await remove();
});
