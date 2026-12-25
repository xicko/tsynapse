import { act, screen } from '@testing-library/react-native';
import { useReducedMotion } from 'react-native-reanimated';

import { RestsWhen } from '../motion/awake';
import { inTheme, renderThemed } from '../testing/render';
import { tamaguiConfig } from '../theme/tamagui.config';
import { RollingText } from './rolling-text';

jest.mock<object>('react-native-reanimated', () => {
  const actual: object = jest.requireActual('react-native-reanimated');
  const calm = { value: jest.fn(() => false) };
  return Object.create(actual, { useReducedMotion: calm }) as object;
});
const isCalm = jest.mocked(useReducedMotion);

const heard = (text: string) => screen.queryAllByText(text, { includeHiddenElements: false });
const rolling = (text: string | RegExp) =>
  screen.queryAllByText(text, { includeHiddenElements: true });
const tokens = () => rolling(/\S/).length;

beforeEach(() => jest.useFakeTimers());
afterEach(() => {
  jest.useRealTimers();
  isCalm.mockReturnValue(false);
});

test('nothing moves until the words change', () => {
  renderThemed(<RollingText parts="Ran 1 command" />);
  expect(heard('Ran 1 command')).toHaveLength(1);
  expect(tokens()).toBe(1);
});

test('words at rest have the colour of those that roll', () => {
  const { rerender } = renderThemed(<RollingText color="$textMuted" parts="Working" />);
  const muted = { color: tamaguiConfig.themes.dark.textMuted.val };
  expect(screen.getByText('Working')).toHaveStyle(muted);
  rerender(inTheme(<RollingText color="$textMuted" parts="Thinking" />));
  expect(rolling('Working')[0]).toHaveStyle(muted);
  act(() => jest.advanceTimersByTime(1_000));
  expect(screen.getByText('Thinking')).toHaveStyle(muted);
});

test('a screen reader finds the new words at once and once, and the old ones not at all', () => {
  const { rerender } = renderThemed(<RollingText parts="Ran 1 command" />);
  rerender(inTheme(<RollingText parts="Ran 2 commands" />));
  expect(heard('Ran 2 commands')).toHaveLength(1);
  expect(heard('Ran 1 command')).toHaveLength(0);
  expect(rolling('1')).toHaveLength(1);
  expect(heard('1')).toHaveLength(0);
});

test('at the end one plain line is left', () => {
  const { rerender } = renderThemed(<RollingText parts="Ran 1 command" />);
  rerender(inTheme(<RollingText parts="Ran 2 commands" />));
  expect(tokens()).toBeGreaterThan(1);
  act(() => jest.advanceTimersByTime(1_000));
  expect(heard('Ran 2 commands')).toHaveLength(1);
  expect(tokens()).toBe(1);
});

test('words that come while others roll wait for their turn, and only the newest ones roll', () => {
  const { rerender } = renderThemed(<RollingText parts="Read 1 file" />);
  rerender(inTheme(<RollingText parts="Read 2 files" />));
  rerender(inTheme(<RollingText parts="Read 3 files" />));
  rerender(inTheme(<RollingText parts="Read 4 files" />));
  expect(heard('Read 4 files')).toHaveLength(1);
  expect(rolling('2')).toHaveLength(1);
  act(() => jest.advanceTimersByTime(400));
  expect(rolling('4')).toHaveLength(1);
  expect(rolling('3')).toHaveLength(0);
  act(() => jest.advanceTimersByTime(1_000));
  expect(tokens()).toBe(1);
});

test.each([
  ['with reduced motion', true, false],
  ['while nobody looks', false, true],
])('%s the words change without a movement', (_, reduced, resting) => {
  isCalm.mockReturnValue(reduced);
  const line = (parts: string) => (
    <RestsWhen resting={resting}>
      <RollingText parts={parts} />
    </RestsWhen>
  );
  const { rerender } = renderThemed(line('Working'));
  rerender(inTheme(line('Thinking')));
  expect(heard('Thinking')).toHaveLength(1);
  expect(tokens()).toBe(1);
});
