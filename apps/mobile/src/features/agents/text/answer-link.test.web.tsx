import { confirm } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { AnswerText } from './answer-text';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(() => Promise.resolve(false)),
}));

const answer =
  '**Look** at [the page](https://x.test/a) <img src=x onerror=y> ![p](https://x.test/p.png)';

test('a link is no address that a browser opens, and the keyboard reaches it', async () => {
  const leave = await drawInBrowser(<AnswerText>{answer}</AnswerText>);
  expect(document.querySelector('a, img, script, iframe, [href], [src]')).toBeNull();
  const [link] = document.querySelectorAll<HTMLElement>('[role=link]');
  expect(link?.textContent).toBe('the page');
  expect(link?.tabIndex).toBe(0);
  link?.focus();
  await doing(() =>
    link?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })),
  );
  await doing(() => link?.click());
  expect(confirm).toHaveBeenCalledTimes(2);
  expect(confirm).toHaveBeenCalledWith(
    expect.objectContaining({ message: 'It leads to x.test.\n\nhttps://x.test/a' }),
  );
  await leave();
});
