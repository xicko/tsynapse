import { act, fireEvent, screen } from '@testing-library/react-native';
import { State } from 'react-native-gesture-handler';
import { fireGestureHandler, getByGestureTestId } from 'react-native-gesture-handler/jest-utils';

import { renderThemed } from '../testing/render';
import { Slider } from './slider';

const never = jest.fn();
const slider = () => screen.getByRole('slider', { name: 'Limit' });

function show(value = 50) {
  const told = { onSlide: jest.fn(), onChoose: jest.fn() };
  renderThemed(
    <Slider label="Limit" shown={`${value}%`} step={5} testID="limit" value={value} {...told} />,
  );
  fireEvent(slider(), 'layout', {
    nativeEvent: { layout: { x: 0, y: 0, width: 224, height: 44 } },
  });
  return told;
}

const toldToReact = () => new Promise((resolve) => setTimeout(resolve, 0));
const drag = (last: State, ...places: readonly number[]) =>
  act(async () => {
    const [first = 0, ...rest] = places;
    fireGestureHandler(getByGestureTestId('limit'), [
      { state: State.BEGAN, x: first },
      { state: State.ACTIVE, x: first },
      ...rest.map((x) => ({ x })),
      { state: last, x: rest.at(-1) ?? first },
    ]);
    await toldToReact();
  });

test('it says what it is and how far it is', () => {
  show(70);
  expect(slider()).toHaveAccessibilityValue({ min: 0, max: 100, now: 70, text: '70%' });
});

test('a finger moves it in steps and chooses when it lets go', async () => {
  const { onSlide, onChoose } = show();
  await drag(State.END, 112, 131, 133, 162);
  expect(onSlide).toHaveBeenCalledWith(60);
  expect(onSlide).toHaveBeenCalledWith(75);
  expect(onChoose.mock.calls).toEqual([[75]]);
});

test('beyond its ends it stays at them', async () => {
  const { onChoose } = show();
  await drag(State.END, 112, 400);
  await drag(State.END, 112, -30);
  await drag(State.END, 112, 12);
  expect(onChoose.mock.calls).toEqual([[100], [0], [0]]);
});

test('a movement that the system takes away chooses nothing', async () => {
  const { onChoose } = show();
  await drag(State.CANCELLED, 112, 160);
  expect(onChoose).not.toHaveBeenCalled();
  expect(slider()).toHaveAccessibilityValue({ now: 50 });
});

test('back where it was nothing is chosen', async () => {
  const { onChoose } = show();
  await drag(State.END, 112, 160, 112);
  expect(onChoose).not.toHaveBeenCalled();
});

test('a screen reader moves it by one step', () => {
  const { onChoose } = show(100);
  fireEvent(slider(), 'accessibilityAction', { nativeEvent: { actionName: 'decrement' } });
  fireEvent(slider(), 'accessibilityAction', { nativeEvent: { actionName: 'increment' } });
  expect(onChoose.mock.calls).toEqual([[95]]);
});

test('while it is off nothing moves it', () => {
  renderThemed(
    <Slider
      disabled
      label="Limit"
      shown="50%"
      step={5}
      testID="limit"
      value={50}
      onChoose={never}
    />,
  );
  expect(slider()).toBeDisabled();
  expect(slider()).toHaveProp('accessibilityActions', []);
  expect(screen.getByText('50%', { includeHiddenElements: true })).toBeOnTheScreen();
});
