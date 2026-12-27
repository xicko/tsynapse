import { act, render, screen } from '@testing-library/react-native';
import { useEffect } from 'react';
import { Text } from 'react-native';

import { renderInApp } from '@/testing/render-in-app';

import { InOrderOfAnswers, useTellAnswer } from './in-order-of-answers';

type Computer = { readonly name: string; readonly answer?: string; readonly away?: true };

function Answer({ name, answer }: Computer) {
  const isHeard = useTellAnswer(name, answer !== undefined);
  return isHeard ? <Text testID="computer">{name}</Text> : null;
}

const asked = jest.fn<undefined, [string]>();
const cancelled = jest.fn<undefined, [string]>();

function Question({ name }: Pick<Computer, 'name'>) {
  useEffect(() => {
    asked(name);
    return () => cancelled(name);
  }, [name]);
  return null;
}

const page = (computers: readonly Computer[], words?: string) => (
  <InOrderOfAnswers
    looking="Searching"
    looked="Searched"
    round={words}
    items={computers}
    computerOf={({ name }) => ({ id: name, displayName: name })}
    isAsked={({ away }) => !away}
    renderQuestion={({ name }) => <Question name={name} />}
    renderItem={(computer) => <Answer key={computer.name} {...computer} />}
    after={<Text>the rest</Text>}
  />
);

const order = () =>
  screen.queryAllByTestId('computer').map(({ props }) => props.children as string);
const rest = () => screen.queryByText('the rest');
const [desk, attic, cellar] = [{ name: 'desk' }, { name: 'attic' }, { name: 'cellar' }];

beforeEach(() => {
  jest.useFakeTimers();
  asked.mockClear();
  cancelled.mockClear();
});
afterEach(() => jest.useRealTimers());

test('an answer stands below those before it, and one line says who still looks', () => {
  const { rerender } = renderInApp(page([desk, attic, cellar]));
  expect(order()).toEqual([]);
  expect(screen.getByRole('status')).toHaveTextContent('Searching desk and 2 other computers…');
  rerender(page([desk, attic, { ...cellar, answer: '1' }]));
  expect(order()).toEqual(['cellar']);
  rerender(page([{ ...desk, answer: '2' }, attic, { ...cellar, answer: '1' }]));
  expect(order()).toEqual(['cellar', 'desk']);
  expect(screen.getByRole('status')).toHaveTextContent('Searching attic…');
  rerender(page([{ ...desk, answer: '2' }, { ...attic, answer: '3' }, cellar]));
  expect(order()).toEqual(['cellar', 'desk', 'attic']);
  expect(screen.getByRole('status')).toHaveTextContent('Searched 3 computers');
});

test('new words begin a new order', () => {
  const { rerender } = renderInApp(page([desk, { ...attic, answer: '1' }], 'plan'));
  expect(order()).toEqual(['attic']);
  rerender(page([desk, attic], 'plans'));
  expect(order()).toEqual([]);
  rerender(page([{ ...desk, answer: '2' }, attic], 'plans'));
  expect(order()).toEqual(['desk']);
});

test('what stands below comes with the last answer, or after a while, and hides for new words', () => {
  const away: Computer = { name: 'cellar', away: true };
  const { rerender } = renderInApp(page([desk, away], 'plan'));
  expect(rest()).toBeNull();
  rerender(page([{ ...desk, answer: '1' }, away], 'plan'));
  expect(rest()).toBeVisible();
  rerender(page([{ ...desk, answer: '1' }, attic, away], 'plan'));
  expect(rest()).toBeVisible();
  rerender(page([desk, attic, away], 'plans'));
  expect(rest()).not.toBeVisible();
  act(() => jest.advanceTimersByTime(9_900));
  expect(rest()).not.toBeVisible();
  act(() => jest.advanceTimersByTime(200));
  expect(rest()).toBeVisible();
});

test('an answer that comes after what stands below opens under it and pushes nothing', () => {
  const all = () =>
    screen
      .getAllByText(/^(desk|attic|cellar|the rest)$/)
      .map(({ props }) => props.children as string);
  const [desk, attic, cellar] = [{ name: 'desk' }, { name: 'attic' }, { name: 'cellar' }];
  render(page([desk, { ...attic, answer: '1' }, cellar]));
  act(() => jest.advanceTimersByTime(3_100));
  expect(all()).toEqual(['attic', 'the rest', 'desk', 'cellar']);
  screen.rerender(page([desk, { ...attic, answer: '1' }, { ...cellar, answer: '2' }]));
  expect(all()).toEqual(['attic', 'the rest', 'cellar', 'desk']);
});

test('who changes its place is drawn anew there, but keeps its question', () => {
  const [desk, attic, cellar] = [{ name: 'desk' }, { name: 'attic' }, { name: 'cellar' }];
  const drawn = () => screen.getAllByTestId('computer');
  render(page([desk, attic, cellar]));
  const [deskAtFirst, atticAtFirst, cellarAtFirst] = drawn();
  screen.rerender(page([{ ...desk, answer: '1' }, attic, cellar]));
  const [deskAnswered, , cellarLowered] = drawn();
  expect(deskAnswered).toBe(deskAtFirst);
  expect(cellarLowered).not.toBe(cellarAtFirst);
  screen.rerender(page([{ ...desk, answer: '1' }, attic, { ...cellar, answer: '2' }]));
  const [, cellarRaised, atticLowered] = drawn();
  expect(cellarRaised).not.toBe(cellarLowered);
  expect(atticLowered).not.toBe(atticAtFirst);
  expect(asked).toHaveBeenCalledTimes(3);
  expect(cancelled).not.toHaveBeenCalled();
});

test('a computer that sleeps moves nobody', () => {
  const [desk, attic] = [{ name: 'desk', away: true } as const, { name: 'attic' }];
  render(page([desk, attic]));
  const atFirst = screen.getAllByTestId('computer')[1];
  screen.rerender(page([desk, { ...attic, answer: '1' }]));
  expect(order()).toEqual(['attic', 'desk']);
  expect(screen.getAllByTestId('computer')[0]).toBe(atFirst);
});
