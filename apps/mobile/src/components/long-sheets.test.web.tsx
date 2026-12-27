import { BottomSheet, Button, Text } from '@tsynapse/ui';
import { SheetHost, SheetManager } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';

import { sheets } from '@/sheets/app-sheets';
import { doing, drawInBrowser, whenDrawn } from '@/testing/draw-in-browser';

const windowHeight = 800;

async function open(content: ReactNode, height: number) {
  jest.spyOn(Element.prototype, 'scrollHeight', 'get').mockReturnValue(height);
  const LongSheet = () => (
    <BottomSheet id="device-name-sheet" title="How it works">
      {content}
    </BottomSheet>
  );
  const remove = await drawInBrowser(
    <SheetHost sheets={{ ...sheets, 'device-name-sheet': LongSheet }} />,
    360,
    windowHeight,
  );
  await doing(() => void SheetManager.show('device-name-sheet'));
  await whenDrawn('[role=dialog] button');
  return remove;
}

const stop = () => document.querySelector('[role=dialog] [role=group][tabindex="0"]');

afterEach(() => jest.restoreAllMocks());

test('the keys reach the words of a sheet that has nothing to press and must scroll', async () => {
  const remove = await open(<Text>A lot of words</Text>, 2 * windowHeight);
  expect(stop()?.getAttribute('aria-label')).toBe('How it works');
  expect(stop()?.textContent).toBe('A lot of words');
  await remove();
});

test.each([
  ['fits', <Text key="words">Few words</Text>, windowHeight],
  ['has a button', <Button key="button">Continue</Button>, 2 * windowHeight],
])('a sheet that %s has no such stop', async (_, content, height) => {
  const remove = await open(content, height);
  expect(stop()).toBeNull();
  await remove();
});
