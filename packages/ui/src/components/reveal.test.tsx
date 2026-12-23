import { act, screen } from '@testing-library/react-native';
import { useState } from 'react';
import { Text } from 'react-native';

import { renderThemed } from '../testing/render';
import { Reveal } from './reveal';

let setOpen: (open: boolean) => void;

function Note({ openAtFirst }: { readonly openAtFirst: boolean }) {
  const [open, change] = useState(openAtFirst);
  setOpen = change;
  return (
    <Reveal open={open}>
      <Text>More</Text>
    </Reveal>
  );
}

const visible = () => screen.queryByText('More', { includeHiddenElements: false });
const present = () => screen.queryByText('More', { includeHiddenElements: true });

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('nothing is there while it is closed', () => {
  renderThemed(<Note openAtFirst={false} />);
  expect(present()).toBeNull();
  act(() => setOpen(true));
  expect(visible()).toBeOnTheScreen();
});

test('the content stays until it has folded, but is hidden from a screen reader at once', () => {
  renderThemed(<Note openAtFirst />);
  act(() => setOpen(false));
  expect(visible()).toBeNull();
  expect(present()).toBeOnTheScreen();
  act(() => jest.advanceTimersByTime(1_000));
  expect(present()).toBeNull();
});
