import { BottomSheet, confirm, TextField } from '@tsynapse/ui';
import { getSheetStack, SheetHost, SheetManager } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { sheets } from '@/sheets/app-sheets';
import { openSheet } from '@/sheets/open-sheet';
import { layOutAt } from '@/testing/browser-layout';
import { closing, doing, drawInBrowser } from '@/testing/draw-in-browser';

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

const openSheets = () => getSheetStack().map(({ id }) => id);
const openNameSheet = () => void SheetManager.show('device-name-sheet');
const pressOutside = (id: string) => byId(`${id}-backdrop`)?.click();
const escape = () => {
  for (const kind of ['keydown', 'keyup']) {
    document.dispatchEvent(new KeyboardEvent(kind, { key: 'Escape', bubbles: true }));
  }
};
const pressEscape = () => closing(escape);

async function ask() {
  const answers: boolean[] = [];
  const request = {
    title: 'Delete it?',
    message: 'For good.',
    confirmLabel: 'Delete',
    icon: 'delete',
    because: 'lost',
  } as const;
  await doing(() => void confirm(request).then((answer) => answers.push(answer)));
  return answers;
}

describe.each([
  ['wide', 1280],
  ['narrow', 390],
])('in a %s window', (_, width) => {
  let remove: () => Promise<void>;

  beforeEach(async () => {
    remove = await drawInBrowser(
      <>
        <button id="opener">Open</button>
        <SheetHost sheets={{ ...sheets, 'device-name-sheet': NameSheet }} />
      </>,
      width,
    );
    document.getElementById('opener')?.focus();
  });

  afterEach(() => remove());

  test('a question has the focus on Cancel and gives it back after the answer', async () => {
    const answers = await ask();
    expect(document.activeElement).toBe(button('Cancel'));
    await closing(() => button('Delete')?.click());
    expect(answers).toEqual([true]);
    expect(document.activeElement?.id).toBe('opener');
  });

  test('a press outside answers no', async () => {
    const answers = await ask();
    await closing(() => pressOutside('confirm-sheet'));
    expect(answers).toEqual([false]);
  });

  test('a screen reader hears the title and nothing of the page behind', async () => {
    await ask();
    const dialog = document.querySelector('[role=dialog]');
    expect(dialog?.getAttribute('aria-label')).toBe('Delete it?');
    expect(dialog?.getAttribute('aria-modal')).toBe('true');
  });

  test('Escape closes only the sheet on top', async () => {
    await doing(openNameSheet);
    const answers = await ask();
    expect(document.activeElement).toBe(button('Cancel'));
    await pressEscape();
    expect(answers).toEqual([false]);
    expect(openSheets()).toEqual(['device-name-sheet']);
    expect(document.activeElement).toBe(nameField());
    await pressEscape();
    expect(openSheets()).toEqual([]);
  });

  test('Escape asks before typed text goes', async () => {
    await doing(openNameSheet);
    await type('desktop');
    await doing(escape);
    expect(document.body.textContent).toContain('Discard what you typed?');
    await closing(() => button('Cancel')?.click());
    expect(openSheets()).toEqual(['device-name-sheet']);
    expect(nameField()?.value).toBe('desktop');
    await doing(escape);
    await closing(() => button('Discard')?.click());
    expect(openSheets()).toEqual([]);
  });

  test('a press outside closes a form only while nothing was typed', async () => {
    await doing(openNameSheet);
    expect(document.activeElement).toBe(nameField());
    await type('desktop');
    await doing(() => pressOutside('device-name-sheet'));
    expect(nameField()?.value).toBe('desktop');
    expect(document.activeElement).toBe(nameField());
    await type('desk');
    await closing(() => pressOutside('device-name-sheet'));
    expect(nameField()).toBeNull();
  });

  test('a sheet closes the one that is open, and its caller hears that', async () => {
    const closed = jest.fn();
    await doing(() => void openSheet('device-name-sheet').then(closed));
    await closing(() => void openSheet('shortcuts-sheet'));
    expect(closed).toHaveBeenCalledTimes(1);
    expect(openSheets()).toEqual(['shortcuts-sheet']);
  });

  test('a sheet goes together with the page that could show it', async () => {
    const answers = await ask();
    await remove();
    expect(answers).toEqual([false]);
    expect(openSheets()).toEqual([]);
  });
});

test('a window that gets narrow keeps what was typed', async () => {
  const remove = await drawInBrowser(<SheetHost sheets={{ 'device-name-sheet': NameSheet }} />);
  await doing(openNameSheet);
  await type('desktop');
  await doing(() => layOutAt(390, 800));
  expect(nameField()?.value).toBe('desktop');
  await remove();
});
