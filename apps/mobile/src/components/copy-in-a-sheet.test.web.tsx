import { BottomSheet } from '@tsynapse/ui';
import { SheetHost, SheetManager } from '@tsynapse/ui/sheets';

import { sheets } from '@/sheets/app-sheets';
import { doing, drawInBrowser, whenDrawn } from '@/testing/draw-in-browser';

import { CopyButton } from './copy-button';

const command = 'curl -fsSL http://hub/install.sh | sh';
const copied: string[] = [];

const markedIn = (element: Element | null) =>
  element instanceof HTMLTextAreaElement
    ? element.value.slice(element.selectionStart, element.selectionEnd)
    : String(document.getSelection());

const CommandSheet = () => (
  <BottomSheet id="device-name-sheet" title="Add a computer">
    <CopyButton label="Copy command" text={command} />
  </BottomSheet>
);

test('a sheet that keeps the focus lets its text be copied over plain HTTP', async () => {
  expect(navigator).not.toHaveProperty('clipboard');
  const execCommand = () => copied.push(markedIn(document.activeElement)) > 0;
  Object.assign(document, { execCommand });
  const all = { ...sheets, 'device-name-sheet': CommandSheet };
  const remove = await drawInBrowser(<SheetHost sheets={all} />);
  await doing(() => void SheetManager.show('device-name-sheet'));
  const button = await whenDrawn('[role=dialog] button[aria-label="Copy command"]');
  await doing(() => button.click());
  expect(copied).toEqual([command]);
  await remove();
});
