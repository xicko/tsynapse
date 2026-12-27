import { SwitchRow } from '@tsynapse/ui';
import * as reanimated from 'react-native-reanimated';

import { drawInBrowser } from '@/testing/draw-in-browser';

jest.mock('react-native-reanimated', () => {
  const actual = jest.requireActual<typeof reanimated>('react-native-reanimated');
  return Object.create(actual, { useReducedMotion: { value: jest.fn(() => false) } }) as object;
});

let remove = () => Promise.resolve();
afterEach(async () => {
  await remove();
  jest.mocked(reanimated.useReducedMotion).mockReturnValue(false);
});

async function movementOfSwitch() {
  remove = await drawInBrowser(
    <SwitchRow label="Alerts" icon="notifications" value onChange={jest.fn()} />,
  );
  const parts = [...document.querySelectorAll<HTMLElement>('[style*="transition"]')];
  return parts.map((part) => part.style.transition).filter(Boolean);
}

test('a switch names its movement in the words of CSS', async () => {
  expect(await movementOfSwitch()).toEqual([
    'opacity 200ms cubic-bezier(0.23, 1, 0.32, 1)',
    'background-color 200ms cubic-bezier(0.23, 1, 0.32, 1)',
    'transform 200ms cubic-bezier(0.23, 1, 0.32, 1), background-color 200ms cubic-bezier(0.23, 1, 0.32, 1)',
  ]);
});

test('nothing moves for people who want no motion', async () => {
  jest.mocked(reanimated.useReducedMotion).mockReturnValue(true);
  expect(await movementOfSwitch()).toEqual([]);
});
