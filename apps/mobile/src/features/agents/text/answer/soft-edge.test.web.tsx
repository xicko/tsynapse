import { drawInBrowser } from '@/testing/draw-in-browser';

import { AnswerText } from '../answer-text';

test('the soft edge stands at the end of the words, not on a line of its own', async () => {
  const leave = await drawInBrowser(<AnswerText live>The cart is empty</AnswerText>);
  const edge = document.querySelector('[aria-hidden="true"]');
  expect(edge && getComputedStyle(edge).display).toBe('inline-flex');
  await leave();
});
