import '@tsynapse/ui/content/chart/drawn-line-chart';
import { LineChart } from '@tsynapse/ui/content/line-chart';

import { doing, drawInBrowser, whenDrawn } from '@/testing/draw-in-browser';

const lines = [
  { name: 'Sent', points: [7, 8, 9].map((value, at) => ({ at: at * 60_000, value })) },
];

test('the arrow keys go through the values, and leaving shows the last one again', async () => {
  const leave = await drawInBrowser(<LineChart label="Network" lines={lines} empty="No values" />);
  const plot = await whenDrawn('[role=slider]');
  const said = () => plot.getAttribute('aria-valuetext')?.split(', ')[1];
  const press = (key: string) => {
    const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
    return doing(() => plot.dispatchEvent(event)).then(() => event.defaultPrevented);
  };
  await doing(() => plot.focus());
  expect(said()).toBe('Sent 9');
  expect(await press('ArrowLeft')).toBe(true);
  expect(said()).toBe('Sent 8');
  await press('Home');
  expect(said()).toBe('Sent 7');
  expect(await press('Tab')).toBe(false);
  await doing(() => plot.blur());
  expect(said()).toBe('Sent 9');
  await leave();
});
