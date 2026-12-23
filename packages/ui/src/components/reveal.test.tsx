import { act, fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';
import { StyleSheet, Text, type ViewStyle } from 'react-native';

import { renderThemed } from '../testing/render';
import { Reveal, SmoothHeight } from './reveal';

function Note({ openAtFirst }: { readonly openAtFirst: boolean }) {
  const [open, setOpen] = useState(openAtFirst);
  return (
    <>
      <Text onPress={() => setOpen(!open)}>Switch</Text>
      <Reveal open={open}>
        <Text>More</Text>
      </Reveal>
    </>
  );
}

const press = () => fireEvent.press(screen.getByText('Switch'));
const visible = () => screen.queryByText('More', { includeHiddenElements: false });
const present = () => screen.queryByText('More', { includeHiddenElements: true });

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('nothing is there while it is closed', () => {
  renderThemed(<Note openAtFirst={false} />);
  expect(present()).toBeNull();
  press();
  expect(visible()).toBeOnTheScreen();
});

test('the content stays until it has folded, but is hidden from a screen reader at once', () => {
  renderThemed(<Note openAtFirst />);
  press();
  expect(visible()).toBeNull();
  expect(present()).toBeOnTheScreen();
  act(() => jest.advanceTimersByTime(1_000));
  expect(present()).toBeNull();
});

function measured(height: number) {
  const fold = screen.getByText('More', { includeHiddenElements: true }).parent?.parent;
  if (fold) {
    fireEvent(fold, 'layout', { nativeEvent: { layout: { x: 0, y: 0, width: 100, height } } });
  }
}

const frameNow = () => {
  const frames = screen.UNSAFE_getAllByProps({ 'aria-hidden': false });
  const style = frames.at(-1)?.props['style'] as ViewStyle | undefined;
  return StyleSheet.flatten([style]);
};
const heightNow = () => frameNow()?.height;

test('what was open from the start has its own height, and what opens later gets the measured one', () => {
  const { unmount } = renderThemed(<Note openAtFirst />);
  measured(40);
  expect(heightNow()).toBeUndefined();
  unmount();
  renderThemed(<Note openAtFirst={false} />);
  press();
  expect(heightNow()).toBe(0);
  measured(40);
  expect(heightNow()).toBe(40);
  measured(90);
  expect(heightNow()).toBe(90);
});

test('a frame with a height does not limit how high its content is measured', () => {
  renderThemed(<Note openAtFirst={false} />);
  press();
  expect(frameNow()).toMatchObject({ height: 0, overflow: 'scroll' });
  measured(40);
  expect(frameNow()).toMatchObject({ height: 40, overflow: 'scroll' });
});

test('a frame follows what moves inside it, and has a height of its own again afterwards', () => {
  renderThemed(
    <SmoothHeight>
      <Note openAtFirst={false} />
    </SmoothHeight>,
  );
  const outer = () => {
    const [frame] = screen.UNSAFE_getAllByProps({ 'aria-hidden': false });
    return StyleSheet.flatten([frame?.props['style'] as ViewStyle | undefined])?.height;
  };
  const measureOuter = (height: number) =>
    fireEvent(screen.getByText('Switch').parent?.parent ?? screen.root, 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 100, height } },
    });
  measureOuter(20);
  expect(outer()).toBe(20);
  press();
  measured(40);
  expect(outer()).toBeUndefined();
  measureOuter(60);
  act(() => jest.advanceTimersByTime(1_000));
  expect(outer()).toBe(60);
});
