import { NumberField } from '@tsynapse/ui/fields/number-field';
import { useState } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

function Size() {
  const [size, setSize] = useState<number | undefined>(1.5);
  return (
    <NumberField
      label="Size"
      unit="GB"
      least={0.5}
      most={64}
      step={0.1}
      value={size}
      onChange={setSize}
    />
  );
}

const field = () => document.querySelector<HTMLInputElement>('[role="spinbutton"]');
const press = (key: string) =>
  doing(() => field()?.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true })));

test('the keys of a spin button change the number and stay inside its limits', async () => {
  const leave = await drawInBrowser(<Size />);
  const values: unknown[] = [];
  for (const key of ['ArrowUp', 'PageUp', 'ArrowDown', 'Home', 'ArrowDown', 'End', 'ArrowUp']) {
    await press(key);
    values.push(field()?.value);
  }
  expect(values).toEqual(['1.6', '2.6', '2.5', '0.5', '0.5', '64', '64']);
  expect(field()?.getAttribute('aria-valuetext')).toBe('64 GB');
  expect(field()?.getAttribute('aria-valuemax')).toBe('64');
  expect([...document.querySelectorAll('button')].map(({ tabIndex }) => tabIndex)).toEqual([
    -1, -1,
  ]);
  await leave();
});
