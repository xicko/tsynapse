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
const veilWidth = () => {
  const styles = screen.UNSAFE_getByType(SoftEdge).findAll(({ props }) => {
    const { style } = props as { readonly style?: { readonly backgroundImage?: string } };
    return style?.backgroundImage !== undefined;
  });
  return (styles[0]?.props as { readonly style: { readonly width: number } }).style.width;
};

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('new words come through a soft edge that leaves when no more come', () => {
  const { rerender } = render(page('The cart', true));
  expect(veils()).toBe(1);
  pass(100);
  pass(300);
  expect(veils()).toBe(0);
  rerender(page('The cart is empty', true));
  expect(screen.getByText('The cart is empty')).toBeOnTheScreen();
  expect(veils()).toBe(1);
  pass(100);
  pass(300);
  expect(veils()).toBe(0);
});

test('words that were read already do not get soft again', () => {
  const { rerender } = render(page('The cart', true));
  pass(100);
  pass(300);
  rerender(page('The cart is', true));
  expect(veilWidth()).toBeCloseTo(' is'.length * 0.32 * 24);
  rerender(page('The cart is empty when the test begins', true));
  expect(veilWidth()).toBe(96);
});

test('only the newest line has it', () => {
  const { rerender } = render(page('One', true));
  pass(100);
  pass(300);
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
