import { act, screen } from '@testing-library/react-native';
import { useReducedMotion } from 'react-native-reanimated';

import { RestsWhen } from '../motion/awake';
import { marks, type RingState } from '../motion/ring-marks';
import { inTheme, renderThemed } from '../testing/render';
import { StateRing } from './state-ring';

jest.mock<object>('react-native-reanimated', () => {
  const actual: object = jest.requireActual('react-native-reanimated');
  const calm = { value: jest.fn(() => false) };
  return Object.create(actual, { useReducedMotion: calm }) as object;
});
const isCalm = jest.mocked(useReducedMotion);

type Moving = {
  readonly jestAnimatedStyle?: { readonly value?: { readonly transform?: [{ rotate: string }] } };
  readonly animatedProps?: { readonly strokeDashoffset?: number };
  readonly d?: string;
};

const parts = () => screen.UNSAFE_root.findAll(() => true).map(({ props }) => props as Moving);
const angles = () =>
  screen.UNSAFE_root.findAll(({ type }) => typeof type === 'string')
    .map(({ props }) => props as Moving)
    .flatMap(({ jestAnimatedStyle }) => jestAnimatedStyle?.value?.transform?.[0].rotate ?? []);
const drawnMark = () => parts().find(({ d }) => d !== undefined)?.d;
const offset = () =>
  parts().find(({ animatedProps }) => animatedProps?.strokeDashoffset !== undefined)?.animatedProps
    ?.strokeDashoffset;
const pass = (time: number) => {
  for (let passed = 0; passed < time; passed += 50) act(() => jest.advanceTimersByTime(50));
};
const isTurning = () => {
  const before = angles();
  pass(100);
  return angles().some((angle, index) => angle !== before[index]);
};

beforeEach(() => jest.useFakeTimers());
afterEach(() => {
  jest.useRealTimers();
  isCalm.mockReturnValue(false);
});

test.each(['done', 'failed', 'stopped'] as const)(
  'a ring that is %s from the start has its sign and nothing that moves',
  (state) => {
    renderThemed(<StateRing state={state} />);
    expect(drawnMark()).toBe(marks[state].path);
    expect(offset()).toBeUndefined();
    expect(angles()).toHaveLength(0);
  },
);

test.each(['done', 'failed'] as const)(
  'a working ring turns, closes and is %s, and then nothing is left that moves',
  (state) => {
    const { rerender } = renderThemed(<StateRing state="working" />);
    expect(isTurning()).toBe(true);
    rerender(inTheme(<StateRing state={state} />));
    pass(50);
    expect(drawnMark()).toBe(marks[state].path);
    expect(offset()).toBe(0);
    expect(isTurning()).toBe(true);
    pass(300);
    expect(isTurning()).toBe(false);
    pass(2_000);
    expect(drawnMark()).toBe(marks[state].path);
    expect(offset()).toBeUndefined();
  },
);

test('a ring that works again after its end turns again', () => {
  const at = (state: RingState) => inTheme(<StateRing state={state} />);
  const { rerender } = renderThemed(<StateRing state="working" />);
  rerender(at('done'));
  pass(3_000);
  rerender(at('working'));
  pass(50);
  expect(offset()).toBe(marks.done.length);
  expect(isTurning()).toBe(true);
});

test('with reduced motion the ring has every state at once and never turns', () => {
  isCalm.mockReturnValue(true);
  const { rerender } = renderThemed(<StateRing state="working" />);
  expect(isTurning()).toBe(false);
  rerender(inTheme(<StateRing state="done" />));
  expect(drawnMark()).toBe(marks.done.path);
  expect(offset()).toBeUndefined();
});

test('nothing turns while nobody looks', () => {
  const at = (resting: boolean) => (
    <RestsWhen resting={resting}>
      <StateRing state="working" />
    </RestsWhen>
  );
  const { rerender } = renderThemed(at(false));
  expect(isTurning()).toBe(true);
  const [last] = angles();
  rerender(inTheme(at(true)));
  expect(isTurning()).toBe(false);
  expect(angles()).toEqual([last]);
});

test('all rings turn as one, in under 20 steps a second, also after a rest', () => {
  const rings = (count: number, isResting = false) => (
    <>
      <StateRing state="working" />
      <RestsWhen resting={isResting}>
        {Array.from({ length: count }, (_, index) => (
          <StateRing key={index} state="working" />
        ))}
      </RestsWhen>
    </>
  );
  const { rerender } = renderThemed(rings(0));
  pass(400);
  rerender(inTheme(rings(2)));
  pass(100);
  rerender(inTheme(rings(2, true)));
  pass(250);
  rerender(inTheme(rings(2)));
  const drawn = new Set<string>();
  for (let passed = 0; passed < 1_000; passed += 1) {
    act(() => jest.advanceTimersByTime(1));
    const seen = new Set(angles());
    expect(angles()).toHaveLength(3);
    if (passed <= 50) continue;
    expect(seen.size).toBe(1);
    for (const angle of seen) drawn.add(angle);
  }
  expect(drawn.size).toBeLessThan(20);
  expect(drawn.size).toBeGreaterThan(15);
});
