import { BottomSheet, confirm, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, SheetProvider, SheetRegister } from 'react-native-actions-sheet';

import { sheets } from '@/sheets/app-sheets';
import { openSheet } from '@/sheets/open-sheet';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

function NameSheet() {
  const [name, setName] = useState('desk');
  return (
    <BottomSheet id="device-name-sheet" title="Rename">
      <TextField label="Name" value={name} onChangeText={setName} />
    </BottomSheet>
  );
}

const byId = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const button = (name: string) =>
  [...document.querySelectorAll('button')].find(({ textContent }) => textContent === name);

const nameField = () => document.querySelector<HTMLInputElement>('input[aria-label=Name]');
const type = (text: string) =>
  doing(() => {
    const field = nameField();
    if (!field) throw new Error('there is no field for a name');
    Reflect.set(HTMLInputElement.prototype, 'value', text, field);
    field.dispatchEvent(new Event('input', { bubbles: true }));
  });

let remove: () => Promise<void>;

beforeEach(async () => {
  remove = await drawInBrowser(
    <>
      <button id="opener">Open</button>
      <SheetProvider>
        <SheetRegister sheets={{ ...sheets, 'device-name-sheet': NameSheet }} />
      </SheetProvider>
    </>,
  );
  document.getElementById('opener')?.focus();
});

afterEach(() => remove());

async function ask() {
  const answers: boolean[] = [];
  const request = { title: 'Delete it?', message: 'For good.', confirmLabel: 'Delete' };
  await doing(() => void confirm(request).then((answer) => answers.push(answer)));
  return answers;
}

test('a question has the focus on Cancel and gives it back after the answer', async () => {
  const answers = await ask();
  expect(document.activeElement).toBe(button('Cancel'));
  await doing(() => button('Delete')?.click());
  expect(answers).toEqual([true]);
  expect(document.activeElement?.id).toBe('opener');
});

test('a press outside answers no', async () => {
  const answers = await ask();
  await doing(() => byId('confirm-sheet-backdrop')?.click());
  expect(answers).toEqual([false]);
});

test('Escape answers no', async () => {
  const answers = await ask();
  await doing(() => {
    for (const type of ['keydown', 'keyup']) {
      document.dispatchEvent(new KeyboardEvent(type, { key: 'Escape', bubbles: true }));
    }
  });
  expect(answers).toEqual([false]);
});

test('the first field has the focus', async () => {
  await doing(() => void SheetManager.show('device-name-sheet'));
  expect(document.activeElement?.tagName).toBe('INPUT');
});

test('a press outside closes a form only while nothing was typed', async () => {
  await doing(() => void SheetManager.show('device-name-sheet'));
  await type('desktop');
  await doing(() => byId('device-name-sheet-backdrop')?.click());
  expect(nameField()?.value).toBe('desktop');
  expect(document.activeElement).toBe(nameField());
  await type('desk');
  await doing(() => byId('device-name-sheet-backdrop')?.click());
  expect(nameField()).toBeNull();
});

test('a sheet closes the one that is open, and its caller hears that', async () => {
  const closed = jest.fn();
  await doing(() => void openSheet('device-name-sheet').then(closed));
  await doing(() => void openSheet('shortcuts-sheet'));
  await doing(() => undefined);
  expect(nameField()).toBeNull();
  expect(closed).toHaveBeenCalledTimes(1);
  expect(byId('shortcuts-sheet-backdrop')).not.toBeNull();
});
