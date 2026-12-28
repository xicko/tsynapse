import { BottomSheet, MultiChoiceGroup, TextField } from '@tsynapse/ui';
import { SheetHost, SheetManager } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { sheets } from '@/sheets/app-sheets';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { FormButtons } from './form-buttons';

const sheetId = 'device-name-sheet';
const refused = 'Choose a computer.';
const nothing = () => undefined;

let answer: () => void;

function LongForm() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const ask = () => {
    setBusy(true);
    answer = () => {
      setError(refused);
      setBusy(false);
    };
  };
  return (
    <BottomSheet id={sheetId} title="New rule">
      <MultiChoiceGroup
        label="Computers"
        choices={[{ value: 'desk', label: 'desk' }]}
        selected={[]}
        error={error}
        onChange={nothing}
      />
      <TextField label="Name" value="" onChangeText={nothing} />
      <FormButtons
        submitLabel="Turn on"
        icon="rule"
        busy={busy}
        onCancel={nothing}
        onSubmit={ask}
      />
    </BottomSheet>
  );
}

const button = () =>
  [...document.querySelectorAll<HTMLElement>('button')].find(
    ({ textContent }) => textContent === 'Turn on',
  );
const computer = () => document.querySelector('[role=checkbox]');
const scrollTo = jest.fn();
let remove: () => Promise<void>;

beforeEach(async () => {
  scrollTo.mockClear();
  Element.prototype.scrollTo = scrollTo;
  jest.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ) {
    return this.textContent === refused ? new DOMRect(0, -200, 300, 20) : new DOMRect();
  });
  remove = await drawInBrowser(<SheetHost sheets={{ ...sheets, [sheetId]: LongForm }} />);
  await doing(() => void SheetManager.show(sheetId));
});

afterEach(async () => {
  await remove();
  jest.restoreAllMocks();
});

test('a field takes no letters while the form is saved', async () => {
  const field = () => document.querySelector('input');
  expect(field()?.readOnly).toBe(false);
  await doing(() => button()?.click());
  expect(field()?.readOnly).toBe(true);
  await doing(() => answer());
  expect(field()?.readOnly).toBe(false);
});

test('the button of a form leads to the field that the hub refused, with each press', async () => {
  await doing(() => button()?.click());
  expect(scrollTo).not.toHaveBeenCalled();
  await doing(() => answer());
  expect(scrollTo).toHaveBeenCalledWith({ top: 0, behavior: 'smooth' });
  expect(document.activeElement).toBe(computer());

  scrollTo.mockClear();
  await doing(() => button()?.focus());
  await doing(() => button()?.click());
  await doing(() => answer());
  expect(scrollTo).toHaveBeenCalled();
  expect(document.activeElement).toBe(computer());
});
