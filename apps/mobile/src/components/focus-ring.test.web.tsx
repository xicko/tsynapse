import { Button } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const buttons = () => [...document.querySelectorAll('button')];
const lookOf = (button: HTMLButtonElement | undefined) =>
  `${button?.className} ${button?.style.cssText}`;

test('a button that the focus only passed keeps no ring', async () => {
  const leave = await drawInBrowser(
    <>
      <Button>First</Button>
      <Button>Second</Button>
    </>,
  );
  const [first, second] = buttons();
  const [firstBefore, secondBefore] = [lookOf(first), lookOf(second)];
  await doing(() => {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }));
    first?.focus();
    second?.focus();
  });
  expect(document.activeElement).toBe(second);
  expect(lookOf(second)).not.toBe(secondBefore);
  expect(lookOf(first)).toBe(firstBefore);
  await leave();
});
