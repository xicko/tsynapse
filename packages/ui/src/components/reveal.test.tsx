import { act, fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';
import { StyleSheet, Text, type ViewStyle } from 'react-native';

import { UnseenWhile } from '../motion/unseen';
import { renderThemed } from '../testing/render';
import { HeightsAtOnce, Reveal, SmoothHeight } from './reveal';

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

test('what was open from the start opens smoothly the next time', () => {
  renderThemed(<Note openAtFirst />);
  measured(40);
  press();
  act(() => jest.advanceTimersByTime(1_000));
  press();
  expect(heightNow()).toBe(0);
  measured(40);
  expect(heightNow()).toBe(40);
});

test('a frame with a height does not limit how high its content is measured', () => {
  renderThemed(<Note openAtFirst={false} />);
  press();
  expect(frameNow()).toMatchObject({ height: 0, overflow: 'scroll' });
  measured(40);
  expect(frameNow()).toMatchObject({ height: 40, overflow: 'scroll' });
});

const outer = () => {
  const [frame] = screen.UNSAFE_getAllByProps({ 'aria-hidden': false });
  return StyleSheet.flatten([frame?.props['style'] as ViewStyle | undefined])?.height;
};

const measureOuter = (height: number) =>
  fireEvent(screen.getByText('Switch').parent?.parent ?? screen.root, 'layout', {
    nativeEvent: { layout: { x: 0, y: 0, width: 100, height } },
  });

function moveInside() {
  renderThemed(
    <SmoothHeight>
      <Note openAtFirst={false} />
    </SmoothHeight>,
  );
  measureOuter(20);
  expect(outer()).toBe(20);
  press();
  measured(40);
  expect(outer()).toBeUndefined();
}

test('a frame follows what moves inside it, and has a height of its own again afterwards', () => {
  moveInside();
  measureOuter(60);
  act(() => jest.advanceTimersByTime(1_000));
  expect(outer()).toBe(60);
});

test('a frame that is drawn late does not fall back to the height from before', () => {
  const drawn: FrameRequestCallback[] = [];
  const draw = jest.spyOn(globalThis, 'requestAnimationFrame');
  draw.mockImplementation((callback) => drawn.push(callback));
  moveInside();
  act(() => jest.advanceTimersByTime(1_000));
  expect(outer()).toBeUndefined();
  act(() => drawn.shift()?.(0));
  measureOuter(60);
  act(() => drawn.shift()?.(16));
  expect(outer()).toBe(60);
  draw.mockRestore();
});

test('a height that comes right after the end of a movement still counts', () => {
  moveInside();
  act(() => {
    jest.advanceTimersByTime(1_000);
    measureOuter(60);
  });
  expect(outer()).toBe(60);
});

test('a frame that still opens goes on smoothly when something inside opens too', () => {
  renderThemed(
    <Reveal open appears>
      <Note openAtFirst={false} />
    </Reveal>,
  );
  expect(outer()).toBe(0);
  measureOuter(20);
  press();
  measured(40);
  expect(outer()).toBe(20);
  measureOuter(60);
  expect(outer()).toBe(60);
  act(() => jest.advanceTimersByTime(1_000));
  press();
  expect(outer()).toBeUndefined();
});

test('inside a frame that moves by itself a height changes once', () => {
  renderThemed(
    <HeightsAtOnce value>
      <Note openAtFirst />
    </HeightsAtOnce>,
  );
  press();
  expect(present()).toBeNull();
  press();
  expect(visible()).toBeOnTheScreen();
});

function ShownLater() {
  const [unseen, setUnseen] = useState(true);
  return (
    <UnseenWhile unseen={unseen}>
      <Text onPress={() => setUnseen(false)}>Show</Text>
      <Note openAtFirst={false} />
    </UnseenWhile>
  );
}

test('what nobody sees does not take the time to move', () => {
  renderThemed(<ShownLater />);
  press();
  expect(present()).toBeOnTheScreen();
  press();
  expect(present()).toBeNull();
  fireEvent.press(screen.getByText('Show'));
  press();
  press();
  expect(present()).toBeOnTheScreen();
  act(() => jest.advanceTimersByTime(1_000));
  expect(present()).toBeNull();
});
