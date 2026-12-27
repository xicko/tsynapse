import { Pencil } from '@tamagui/lucide-icons';
import { act, fireEvent, screen, within } from '@testing-library/react-native';
import { View } from 'react-native';

import { IconButton } from '../components/icon-button';
import { renderThemed } from '../testing/render';
import { HintHost, HintHostInside } from './hint-host';

const press = jest.fn();
const box = { left: 300, top: 500, width: 44, height: 44 };
const currentTarget = { getBoundingClientRect: () => box };
const pencil = <IconButton label="Rename" icon={Pencil} onPress={press} />;
const button = () => screen.getByRole('button', { name: 'Rename' });
const hint = () => screen.queryByText('Rename', { includeHiddenElements: true });
const hold = () => {
  fireEvent(button(), 'pressIn', { currentTarget });
  fireEvent(button(), 'longPress', { currentTarget: null });
};
const letGo = () => fireEvent(button(), 'pressOut');
const pass = (time: number) => act(() => jest.advanceTimersByTime(time));

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('a held button with only a picture says its name, also a moment after it', () => {
  renderThemed(
    <>
      {pencil}
      <HintHost />
    </>,
  );
  expect(hint()).toBeNull();
  hold();
  pass(3_000);
  expect(hint()).not.toBeNull();
  letGo();
  pass(1_000);
  expect(hint()).not.toBeNull();
  pass(500);
  expect(hint()).toBeNull();
  expect(press).not.toHaveBeenCalled();
});

test('a hint of a button that went away does not stay', () => {
  renderThemed(
    <>
      {pencil}
      <HintHost />
    </>,
  );
  hold();
  pass(6_000);
  expect(hint()).toBeNull();
});

test('a hint in a sheet stands in the sheet', () => {
  renderThemed(
    <>
      <HintHost />
      <View testID="sheet">
        {pencil}
        <HintHostInside />
      </View>
    </>,
  );
  hold();
  const sheet = within(screen.getByTestId('sheet'));
  expect(sheet.queryByText('Rename', { includeHiddenElements: true })).not.toBeNull();
});
