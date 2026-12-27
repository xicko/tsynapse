import { DateField } from '@tsynapse/ui/dates/date-field';
import { useState } from 'react';
import { SheetProvider, SheetRegister } from 'react-native-actions-sheet';

import { sheets } from '@/sheets/app-sheets';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const told = jest.fn();

function Shown() {
  const [day, setDay] = useState<string | undefined>('2031-12-26');
  return (
    <SheetProvider>
      <SheetRegister sheets={sheets} />
      <DateField
        label="Last day"
        value={day}
        onChange={(next) => {
          told(next);
          setDay(next);
        }}
      />
    </SheetProvider>
  );
}

const focused = () => document.activeElement?.getAttribute('aria-label');
const press = (key: string, options: KeyboardEventInit = {}) =>
  doing(() => {
    const init = { key, bubbles: true, cancelable: true, ...options };
    document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', init));
  });

const field = () => {
  const found = document.querySelector<HTMLInputElement>('input[aria-label="Last day"]');
  if (!found) throw new Error('there is no field for the day');
  return found;
};

const type = (text: string) =>
  doing(() => {
    Reflect.set(HTMLInputElement.prototype, 'value', text, field());
    field().dispatchEvent(new Event('input', { bubbles: true }));
  });

const leave = () =>
  doing(() => field().dispatchEvent(new FocusEvent('focusout', { bubbles: true })));

let remove: () => Promise<void>;

beforeEach(async () => {
  told.mockClear();
  remove = await drawInBrowser(<Shown />);
});

afterEach(() => remove());

test('the keys move through days, weeks and months, and the choice goes back to the button', async () => {
  const button = document.querySelector<HTMLElement>('button[aria-haspopup=dialog]');
  button?.focus();
  await doing(() => button?.click());
  await doing(() => undefined);
  expect(focused()).toBe('Friday, 26 December 2031, chosen');
  await press('ArrowRight');
  await press('ArrowDown');
  expect(focused()).toBe('Saturday, 3 January 2032');
  await press('Home');
  expect(focused()).toBe('Monday, 29 December 2031');
  await press('PageUp');
  expect(focused()).toBe('Saturday, 29 November 2031');
  await press('PageDown', { shiftKey: true });
  expect(focused()).toBe('Monday, 29 November 2032');
  await doing(() => (document.activeElement as HTMLElement).click());
  expect(told.mock.calls).toEqual([['2032-11-29']]);
  expect(field().value).toBe('Mon 29 Nov 2032');
  expect(document.activeElement).toBe(button);
});

test('a day can be typed, and is written out when the field is left', async () => {
  await type('5 jan 2032');
  expect(told.mock.calls).toEqual([['2032-01-05']]);
  expect(field().value).toBe('5 jan 2032');
  await leave();
  expect(field().value).toBe('Mon 5 Jan 2032');
  await type('12/11/2031');
  await leave();
  expect(told).toHaveBeenLastCalledWith(undefined);
  expect(field().value).toBe('12/11/2031');
  expect(document.body.textContent).toContain('Write it as 26 Dec 2026');
});
