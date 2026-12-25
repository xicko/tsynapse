import { act, render, screen } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { TamaguiProvider } from 'tamagui';

import { AnswerText } from '../answer-text';
import { SoftEdge } from './soft-edge';

const page = (text: string, live: boolean) => (
  <TamaguiProvider config={tamaguiConfig} defaultTheme="dark">
    <AnswerText live={live}>{text}</AnswerText>
  </TamaguiProvider>
);
const pass = (time: number) => act(() => jest.advanceTimersByTime(time));
const veils = () =>
  screen.UNSAFE_queryAllByType(SoftEdge).filter((edge) => edge.children.length > 0).length;

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('new words come through a soft edge that leaves when no more come', () => {
  const { rerender } = render(page('The cart', true));
  expect(veils()).toBe(0);
  rerender(page('The cart is empty', true));
  expect(screen.getByText('The cart is empty')).toBeOnTheScreen();
  expect(veils()).toBe(1);
  pass(100);
  pass(300);
  expect(veils()).toBe(0);
});

test('only the newest line has it', () => {
  const { rerender } = render(page('One', true));
  rerender(page('One\n\nTwo', true));
  rerender(page('One\n\nTwo words', true));
  expect(veils()).toBe(1);
  expect(screen.getByText('One')).toBeOnTheScreen();
  expect(screen.getByText('Two words')).toBeOnTheScreen();
});

test('an answer that is finished has none', () => {
  const { rerender } = render(page('Half', true));
  rerender(page('Half and half', true));
  rerender(page('Half and half.', false));
  pass(100);
  pass(300);
  expect(veils()).toBe(0);
  expect(screen.getByText('Half and half.')).toBeOnTheScreen();
});
