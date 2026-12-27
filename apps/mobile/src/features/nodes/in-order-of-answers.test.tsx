import { act, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';

import { InOrderOfAnswers, useTellAnswer } from './in-order-of-answers';

type Computer = { readonly name: string; readonly answer?: string; readonly away?: true };

function Answer({ name, answer }: Computer) {
  useTellAnswer(name, answer !== undefined);
  return <Text testID="computer">{name}</Text>;
}

const page = (computers: readonly Computer[], words?: string) => (
  <InOrderOfAnswers
    round={words}
    items={computers}
    idOf={({ name }) => name}
    isAsked={({ away }) => !away}
    renderItem={(computer) => <Answer key={computer.name} {...computer} />}
    after={<Text>the rest</Text>}
  />
);

const order = () => screen.getAllByTestId('computer').map(({ props }) => props.children as string);
const rest = () => screen.queryByText('the rest');

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('who has answered keeps its place, and who still looks stands below', () => {
  const [desk, attic, cellar] = [{ name: 'desk' }, { name: 'attic' }, { name: 'cellar' }];
  render(page([desk, attic, cellar]));
  expect(order()).toEqual(['desk', 'attic', 'cellar']);
  screen.rerender(page([desk, attic, { ...cellar, answer: '1' }]));
  expect(order()).toEqual(['cellar', 'desk', 'attic']);
  screen.rerender(page([desk, { ...attic, answer: '2' }, { ...cellar, answer: '1' }]));
  expect(order()).toEqual(['cellar', 'attic', 'desk']);
  screen.rerender(page([desk, { ...attic, answer: '2' }, cellar]));
  expect(order()).toEqual(['cellar', 'attic', 'desk']);
});

test('new words begin a new order, but only once somebody answers them', () => {
  const desk = { name: 'desk' };
  const attic = { name: 'attic' };
  render(page([desk, { ...attic, answer: '1' }], 'plan'));
  expect(order()).toEqual(['attic', 'desk']);
  screen.rerender(page([desk, attic], 'plans'));
  expect(order()).toEqual(['attic', 'desk']);
  screen.rerender(page([{ ...desk, answer: '2' }, attic], 'plans'));
  expect(order()).toEqual(['desk', 'attic']);
});

test('what stands below comes with the last answer, or after a while, and stays', () => {
  const away: Computer = { name: 'cellar', away: true };
  render(page([{ name: 'desk' }, away]));
  expect(rest()).toBeNull();
  screen.rerender(page([{ name: 'desk', answer: '1' }, away]));
  expect(rest()).toBeOnTheScreen();
  screen.rerender(page([{ name: 'desk', answer: '1' }, { name: 'attic' }, away]));
  expect(rest()).toBeOnTheScreen();
  screen.unmount();

  render(page([{ name: 'desk' }, away]));
  act(() => jest.advanceTimersByTime(2_900));
  expect(rest()).toBeNull();
  act(() => jest.advanceTimersByTime(200));
  expect(rest()).toBeOnTheScreen();
});
