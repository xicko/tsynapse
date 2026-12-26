import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { PageFrame } from './page-frame';

jest.mock('@/hub/use-hub-address', () => ({ useHubAddress: () => 'http://hub.test:7420' }));

const frame = () => {
  const found = document.querySelector('iframe');
  if (!found) throw new Error('there is no frame');
  return found;
};
const say = (source: Window | null, text: string) =>
  doing(() =>
    window.dispatchEvent(new MessageEvent('message', { source, data: { page: 'reply', text } })),
  );

test('the frame is locked, and only its own page can offer a text', async () => {
  const offered = jest.fn();
  const remove = await drawInBrowser(
    <PageFrame place="/agent-pages/one" title="Plan" onOffered={offered} />,
  );
  expect(frame().getAttribute('sandbox')).toBe('allow-scripts');
  expect(frame().src).toBe('http://hub.test:7420/api/v1/agent-pages/one/view?replies=true');
  await say(window, 'from the app');
  await say(null, 'from nowhere');
  expect(offered).not.toHaveBeenCalled();
  await say(frame().contentWindow, 'A: yes');
  expect(offered.mock.calls).toEqual([['A: yes']]);
  await remove();
});

test('a page that sends messages without a pause is closed and can be opened again', async () => {
  const offered = jest.fn();
  const remove = await drawInBrowser(
    <PageFrame place="/agent-pages/one" title="Plan" onOffered={offered} />,
  );
  const page = frame().contentWindow;
  await doing(() => {
    for (let count = 0; count < 500; count += 1) {
      window.dispatchEvent(
        new MessageEvent('message', { source: page, data: { page: 'reply', text: `${count}` } }),
      );
    }
  });
  expect(offered).toHaveBeenCalledTimes(20);
  expect(document.querySelector('iframe')).toBeNull();
  expect(document.body.textContent).toContain('The page was closed');
  await doing(() => document.querySelector('button')?.click());
  await say(frame().contentWindow, 'A: yes');
  expect(offered).toHaveBeenLastCalledWith('A: yes');
  await remove();
});
