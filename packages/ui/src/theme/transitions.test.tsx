import { renderHook } from '@testing-library/react-native';
import * as reanimated from 'react-native-reanimated';

import { Button } from '../components/button';
import { SwitchRow } from '../components/list';
import { inTheme, renderThemed } from '../testing/render';
import { useTransitions } from './transitions';

jest.mock('react-native-reanimated', () => {
  const actual = jest.requireActual<typeof reanimated>('react-native-reanimated');
  return Object.create(actual, {
    useReducedMotion: { value: jest.fn(() => false) },
    useAnimatedStyle: { value: jest.fn(actual.useAnimatedStyle) },
  }) as object;
});

type Movement = Parameters<typeof useTransitions>[0];

const press = {
  props: { animation: 'quick', animateOnly: ['transform', 'opacity'] },
  style: { opacity: 0.8 },
} as unknown as Movement;

function transitionOf(movement: Movement) {
  return renderHook(() => useTransitions(movement)).result.current;
}

afterEach(() => jest.mocked(reanimated.useReducedMotion).mockReturnValue(false));

test('only what a part names moves, for as long as its pace says', () => {
  expect(transitionOf(press)).toMatchObject({
    style: [
      { opacity: 0.8 },
      { transitionProperty: ['transform', 'opacity'], transitionDuration: 120 },
    ],
  });
});

test('nothing takes time for people who want no motion', () => {
  jest.mocked(reanimated.useReducedMotion).mockReturnValue(true);
  expect(transitionOf(press)).toMatchObject({ style: [{}, { transitionDuration: 0 }] });
});

test('buttons and switches have no style that runs in every frame', () => {
  const parts = (
    <>
      <Button>Save</Button>
      <SwitchRow icon="notifications" label="Alerts" value onChange={jest.fn()} />
    </>
  );
  renderThemed(parts).rerender(inTheme(parts));
  expect(reanimated.useAnimatedStyle).not.toHaveBeenCalled();
});
