import { Info } from '@tamagui/lucide-icons';
import { Button, IconButton } from '@tsynapse/ui';
import { Popover } from '@tsynapse/ui/popover/popover';
import axe from 'axe-core';
import { act } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const saved = jest.fn();
let remove: (() => Promise<void>) | undefined;

const dialog = () => document.querySelector('[role="dialog"]');
const button = (name: string) =>
  [...document.querySelectorAll<HTMLElement>('button')].find(
    (each) => (each.getAttribute('aria-label') ?? each.textContent) === name,
  );
const press = (element: Element | null | undefined) =>
  doing(() => {
    (element as HTMLElement | undefined)?.focus();
    (element as HTMLElement | undefined)?.click();
  });

beforeEach(async () => {
  saved.mockClear();
  remove = await drawInBrowser(
    <Popover
      title="What to show"
      opener={(opens) => <IconButton {...opens} label="Choose" icon={Info} />}
    >
      {(close) => (
        <Button
          onPress={() => {
            saved();
            close();
          }}
        >
          Save
        </Button>
      )}
    </Popover>,
  );
});

afterEach(async () => {
  await remove?.();
});

test('it opens with a name, takes the focus and hands it back after Escape', async () => {
  expect(button('Choose')?.getAttribute('aria-expanded')).toBe('false');
  await press(button('Choose'));
  expect(button('Choose')?.getAttribute('aria-expanded')).toBe('true');
  expect(dialog()?.getAttribute('aria-label')).toBe('What to show');
  expect(dialog()?.contains(document.activeElement)).toBe(true);
  await doing(
    () => void document.dispatchEvent(new KeyboardEvent('keyup', { key: 'Escape', bubbles: true })),
  );
  expect(dialog()).toBeNull();
  expect(document.activeElement).toBe(button('Choose'));
});

test('a press beside it closes it, and what it holds can close it, too', async () => {
  await press(button('Choose'));
  await press(document.querySelector('[data-testid="beside-popover"]'));
  expect(dialog()).toBeNull();
  expect(saved).not.toHaveBeenCalled();
  await press(button('Choose'));
  await press(button('Save'));
  expect(saved).toHaveBeenCalledTimes(1);
  expect(dialog()).toBeNull();
});

test('a screen reader understands every part of it', async () => {
  await press(button('Choose'));
  const { violations } = await act(() =>
    axe.run(document.body, {
      rules: { region: { enabled: false }, 'color-contrast': { enabled: false } },
    }),
  );
  expect(violations.map(({ help, nodes }) => [help, nodes.map(({ html }) => html)])).toEqual([]);
});
