import { act, fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';
import { State } from 'react-native-gesture-handler';
import { fireGestureHandler, getByGestureTestId } from 'react-native-gesture-handler/jest-utils';

import { renderThemed } from '../testing/render';
import { endNear, moved, wantedByKey } from './parts/span';
import { RangeSlider } from './range-slider';

const scale = { least: 0, most: 100, step: 5 };

test.each([
  [10, 0],
  [40, 0],
  [60, 1],
  [90, 1],
])('at %d the end %d is the closest', (wanted, end) => {
  expect(endNear(wanted, [30, 70])).toBe(end);
});

test('two ends at one place part in the direction of the finger', () => {
  expect(endNear(50, [50, 50])).toBeUndefined();
  expect(endNear(45, [50, 50])).toBe(0);
  expect(endNear(55, [50, 50])).toBe(1);
});

test('no end passes the other one or the scale', () => {
  expect(moved([30, 70], 0, 90, scale)).toEqual([70, 70]);
  expect(moved([30, 70], 1, 10, scale)).toEqual([30, 30]);
  expect(moved([30, 70], 1, 140, scale)).toEqual([30, 100]);
});

test('from right to left only the arrows to the sides turn around', () => {
  const after = (isRightToLeft: boolean) =>
    ['ArrowRight', 'ArrowLeft', 'ArrowUp', 'Home', 'a'].map((key) =>
      wantedByKey(key, 50, scale, isRightToLeft),
    );
  expect(after(false)).toEqual([55, 45, 55, 0, undefined]);
  expect(after(true)).toEqual([45, 55, 55, 0, undefined]);
});

const onChoose = jest.fn();

function Hours() {
  const [hours, setHours] = useState<readonly [number, number]>([30, 70]);
  return (
    <RangeSlider
      {...scale}
      label="Load"
      testID="load"
      value={hours}
      onChoose={(next) => {
        onChoose(next);
        setHours(next);
      }}
    />
  );
}

const toldToReact = () => new Promise((resolve) => setTimeout(resolve, 0));
const drag = (...places: readonly number[]) =>
  act(async () => {
    const [first = 0, ...rest] = places;
    fireGestureHandler(getByGestureTestId('load'), [
      { state: State.BEGAN, x: first },
      { state: State.ACTIVE, x: first },
      ...rest.map((x) => ({ x })),
      { state: State.END, x: rest.at(-1) ?? first },
    ]);
    await toldToReact();
  });

test('a finger moves the closest end, a screen reader each of them', async () => {
  renderThemed(<Hours />);
  fireEvent(screen.getByTestId('load-track'), 'layout', {
    nativeEvent: { layout: { x: 0, y: 0, width: 224, height: 44 } },
  });
  await drag(150, 170, 192);
  expect(onChoose.mock.calls).toEqual([[[30, 90]]]);
  const from = screen.getByRole('slider', { name: 'Load, from' });
  fireEvent(from, 'accessibilityAction', { nativeEvent: { actionName: 'increment' } });
  expect(onChoose).toHaveBeenLastCalledWith([35, 90]);
  expect(from).toHaveAccessibilityValue({ min: 0, max: 90, now: 35, text: '35' });
});
