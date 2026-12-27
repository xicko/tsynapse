import { Combobox } from '@tsynapse/ui/fields/combobox';
import { useState } from 'react';
import { SheetProvider } from '@tsynapse/ui/sheets';

import { AppSheets } from '@/sheets/app-sheets';
import { closing, doing, drawInBrowser } from '@/testing/draw-in-browser';

const cities = ['Berlin', 'Bern', 'Oslo', 'Zürich'].map((label) => ({ value: label, label }));

function City() {
  const [city, setCity] = useState<string | undefined>('Bern');
  return (
    <SheetProvider>
      <AppSheets />
      <Combobox label="City" value={city} choices={cities} onChange={setCity} />
    </SheetProvider>
  );
}

const field = () => document.querySelector<HTMLInputElement>('[role="combobox"]');
const opener = () => document.querySelector<HTMLElement>('[aria-haspopup="dialog"]');
const pointedAt = () => {
  const id = field()?.getAttribute('aria-activedescendant');
  return id ? document.getElementById(id)?.textContent : undefined;
};
const send = (key: string) =>
  void (document.activeElement ?? document.body).dispatchEvent(
    new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }),
  );
const press = (key: string) => doing(() => send(key));
const search = (text: string) =>
  doing(() => {
    field()?.setRangeText(text, 0, field()?.value.length ?? 0, 'end');
    field()?.dispatchEvent(new Event('input', { bubbles: true }));
  });

test('arrows open the list and move in it, a search starts at the closest, Enter takes it', async () => {
  const leave = await drawInBrowser(<City />);
  opener()?.focus();
  await press('ArrowDown');
  expect(document.activeElement).toBe(field());
  expect(pointedAt()).toBe('Bern');
  const passed: unknown[] = [];
  for (const key of ['ArrowUp', 'ArrowDown', 'PageDown', 'ArrowDown', 'ArrowUp']) {
    await press(key);
    passed.push(pointedAt());
  }
  expect(passed).toEqual(['Bern', 'Berlin', 'Zürich', 'Zürich', 'Oslo']);
  await search('berl');
  expect(pointedAt()).toBe('Berlin');
  await search('nowhere');
  expect(field()?.getAttribute('aria-expanded')).toBe('false');
  await press('Enter');
  expect(opener()?.textContent).toBe('Bern');
  await search('zur');
  await closing(() => send('Enter'));
  expect(opener()?.textContent).toBe('Zürich');
  expect(field()).toBeNull();
  expect(document.activeElement).toBe(opener());
  await leave();
});
