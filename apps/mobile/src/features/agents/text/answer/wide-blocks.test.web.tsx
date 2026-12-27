import { drawInBrowser } from '@/testing/draw-in-browser';

import { CodeBlock } from './code-block';

const given = 300;

async function drawLine(needed: number) {
  const drawing = drawInBrowser(<CodeBlock language="ts">const total = sum(cart);</CodeBlock>);
  const isContent = (element: HTMLElement) => element.parentElement?.style.overflowX === 'auto';
  jest.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isContent(this) ? needed : given;
  });
  return drawing;
}

const reached = () => document.querySelector('[role=group][tabindex="0"]');

afterEach(() => jest.restoreAllMocks());

test('the keyboard reaches a line of code that is wider than the page', async () => {
  const leave = await drawLine(900);
  expect(reached()?.getAttribute('aria-label')).toBe('TypeScript');
  await leave();
});

test('a line that fits is no stop for the keyboard', async () => {
  const leave = await drawLine(given);
  expect(reached()).toBeNull();
  await leave();
});
