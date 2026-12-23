import { BottomSheet, confirm, TextField } from '@tsynapse/ui';
import { SheetManager, SheetProvider, SheetRegister } from 'react-native-actions-sheet';

import { sheets } from '@/sheets/app-sheets';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

function NameSheet() {
  return (
    <BottomSheet id="device-name-sheet" title="Rename">
      <TextField label="Name" value="" onChangeText={() => undefined} />
    </BottomSheet>
  );
}

const byId = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const button = (name: string) =>
  [...document.querySelectorAll('button')].find(({ textContent }) => textContent === name);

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
