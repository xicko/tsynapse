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
