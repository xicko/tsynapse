import { Row } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

test('a click presses the row, and a right click takes the place of a long press', async () => {
  const calls: string[] = [];
  const remove = await drawInBrowser(
    <Row
      title="laptop"
      onPress={() => calls.push('press')}
      onLongPress={() => calls.push('more')}
    />,
  );
  const row = document.querySelector('button');
  await doing(() => row?.click());
  expect(calls).toEqual(['press']);

  const rightClick = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
  await doing(() => row?.dispatchEvent(rightClick));
  expect(calls).toEqual(['press', 'more']);
  expect(rightClick.defaultPrevented).toBe(true);
  await remove();
});
