import { Slider } from '@tsynapse/ui';
import { useState } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const chosen: number[] = [];
let remove: () => Promise<void>;

function Example() {
  const [value, setValue] = useState(100);
  const [slid, setSlid] = useState<number>();
  const choose = (next: number) => {
    chosen.push(next);
    setValue(next);
  };
  return (
    <Slider
      label="Limit"
      shown={`${slid ?? value}%`}
      step={5}
      value={value}
      onSlide={setSlid}
      onChoose={choose}
    />
  );
}

const field = () => document.querySelector<HTMLInputElement>('input[aria-label="Limit"]');
const tell = (type: string) =>
  doing(() => field()?.dispatchEvent(new Event(type, { bubbles: true })));

async function move(value: number) {
  const input = field();
  if (input) Reflect.set(HTMLInputElement.prototype, 'value', String(value), input);
  await tell('input');
}

beforeEach(async () => {
  chosen.length = 0;
  remove = await drawInBrowser(<Example />);
});

afterEach(() => remove());

test('the control of the browser tells each movement and chooses when it is let go', async () => {
  expect(field()?.type).toBe('range');
  await move(80);
  await move(60);
  expect(field()?.getAttribute('aria-valuetext')).toBe('60%');
  expect(chosen).toEqual([]);
  await tell('change');
  expect(chosen).toEqual([60]);
});

test('back where it was nothing is chosen', async () => {
  await move(30);
  await move(100);
  await tell('change');
  expect(chosen).toEqual([]);
  expect(field()?.getAttribute('aria-valuetext')).toBe('100%');
});
