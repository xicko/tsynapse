import { act, screen } from '@testing-library/react-native';
import { Text } from 'react-native';

import { renderInApp } from '@/testing/render-in-app';

import { InOrderOfAnswers, useTellAnswer } from './in-order-of-answers';

type Computer = { readonly name: string; readonly answer?: string; readonly away?: true };

function Answer({ name, answer }: Computer) {
  const isHeard = useTellAnswer(name, answer !== undefined);
  return isHeard ? <Text testID="computer">{name}</Text> : null;
}

const page = (computers: readonly Computer[], words?: string) => (
  <InOrderOfAnswers
    looking={(names) => `Searching ${names}…`}
    looked={(count) => `Searched ${count} computers`}
    round={words}
    items={computers}
    computerOf={({ name }) => ({ id: name, displayName: name })}
    isAsked={({ away }) => !away}
    renderItem={(computer) => <Answer {...computer} />}
    after={<Text>the rest</Text>}
  />
);

const order = () =>
  screen.queryAllByTestId('computer').map(({ props }) => props.children as string);
const rest = () => screen.queryByText('the rest');
const [desk, attic, cellar] = [{ name: 'desk' }, { name: 'attic' }, { name: 'cellar' }];

beforeEach(() => jest.useFakeTimers());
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
