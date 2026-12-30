import { settles } from '../all-pages/waits.mjs';

import { withLongWordsInLargeLetters } from './large-letters.mjs';

const width = 360;
const whole = 800;
const keyboard = 300;
const untilItRests = 1_500;
const looks = [
  { name: 'usual letters', options: {} },
  { name: 'letters at 200 %', options: { beforeOpening: withLongWordsInLargeLetters } },
];
const heights = [
  { name: 'whole', height: whole, least: 120 },
  { name: 'with a keyboard', height: whole - keyboard, least: 0 },
];

export const busySessions = looks.flatMap((look) =>
  heights.map(({ name, height, least }) => ({
    where: `a busy session (${name}, ${look.name})`,
    height,
    least,
    options: { ...look.options, size: { width, height: whole } },
  })),
);

function findLostParts(least) {
  const isInside = (element) => {
    const { top, bottom, left, width: wide, height } = element.getBoundingClientRect();
    if (top < 0 || bottom > innerHeight) return false;
    const seen = document.elementFromPoint(left + wide / 2, top + height / 2);
    return seen !== null && (element.contains(seen) || seen.contains(element));
  };
  const conversation = document.querySelector('[data-testid="conversation"]');
  const room = Math.round(conversation.getBoundingClientRect().height);
  const send = [...document.querySelectorAll('button')].at(-1);
  const answer = document.querySelector('[data-testid="what to do"]');
  return [
    ...(room < least ? [`the conversation has ${room} points, and ${least} are the least`] : []),
    ...(isInside(send) ? [] : ['the button that sends is not in the window']),
    ...(answer && isInside(answer) ? [] : ['what to do about the request is not in view']),
  ];
}

export async function readLostParts(page, { height, least }) {
  await page.setViewportSize({ width, height });
  await settles(page, untilItRests);
  return page.evaluate(findLostParts, least);
}
