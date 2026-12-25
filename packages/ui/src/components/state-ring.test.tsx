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

type Playing =
  { readonly animationPlayState?: string; readonly animationDelay?: number } | undefined;
type Moving = {
  readonly style?: unknown;
  readonly animatedProps?: { readonly strokeDashoffset?: number };
  readonly d?: string;
};

const parts = () => screen.UNSAFE_root.findAll(() => true).map(({ props }) => props as Moving);
const turns = () =>
  parts()
    .flatMap(({ style }) => (style ?? {}) as Playing | Playing[])
    .filter((style) => style?.animationPlayState);
const playing = () => turns()[0]?.animationPlayState;
const drawnMark = () => parts().find(({ d }) => d !== undefined)?.d;
const offset = () =>
  parts().find(({ animatedProps }) => animatedProps?.strokeDashoffset !== undefined)?.animatedProps
    ?.strokeDashoffset;
const pass = (time: number) => {
  for (let passed = 0; passed < time; passed += 50) act(() => jest.advanceTimersByTime(50));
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
    expect(playing()).toBeUndefined();
  },
);

test.each(['done', 'failed'] as const)(
  'a working ring turns, closes and is %s, and then nothing is left that moves',
  (state) => {
    const { rerender } = renderThemed(<StateRing state="working" />);
    expect(playing()).toBe('running');
    rerender(inTheme(<StateRing state={state} />));
    pass(50);
    expect(drawnMark()).toBe(marks[state].path);
    expect(offset()).toBe(0);
    expect(playing()).toBe('running');
    pass(400);
    expect(playing()).toBeUndefined();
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
  expect(playing()).toBe('running');
  expect(offset()).toBe(marks.done.length);
});

test('with reduced motion the ring has every state at once and never turns', () => {
  isCalm.mockReturnValue(true);
  const { rerender } = renderThemed(<StateRing state="working" />);
  expect(playing()).toBeUndefined();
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
  expect(playing()).toBe('running');
  rerender(inTheme(at(true)));
  expect(playing()).toBe('paused');
});

test('rings that begin at different times turn in step', () => {
  const rings = (count: number) => (
    <>
      {Array.from({ length: count }, (_, index) => (
        <StateRing key={index} state="working" />
      ))}
    </>
  );
  const { rerender } = renderThemed(rings(1));
  const began = Date.now();
  pass(400);
  const passed = Date.now() - began;
  rerender(inTheme(rings(2)));
  const delays = [...new Set(turns().map((style) => style?.animationDelay ?? 0))];
  expect(delays).toHaveLength(2);
  const [first = 0, second = 0] = delays;
  expect(Math.abs((first - second - passed) % 950)).toBe(0);
});
