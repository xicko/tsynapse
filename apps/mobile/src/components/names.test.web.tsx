import { Name } from '@tsynapse/ui';

import { drawInBrowser } from '@/testing/draw-in-browser';

test('a name that is cut at a space keeps the space', async () => {
  const remove = await drawInBrowser(<Name lines={1}>Deploy the shop</Name>);
  const start = [...document.querySelectorAll('span')].find(
    ({ textContent }) => textContent === 'Deploy the ',
  );
  expect(start && getComputedStyle(start).whiteSpace).toBe('pre');
  await remove();
});
