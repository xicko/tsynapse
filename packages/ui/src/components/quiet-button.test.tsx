import { fireEvent, screen } from '@testing-library/react-native';
import { Copy } from '@tamagui/lucide-icons';
import { PixelRatio } from 'react-native';
import { Text, type ColorTokens } from 'tamagui';

import { renderThemed } from '../testing/render';
import { themes } from '../theme/themes';
import { QuietButton } from './quiet-button';

const nothing = jest.fn();
afterEach(() => jest.restoreAllMocks());

const Picture = (({ color }: { readonly color?: ColorTokens }) => (
  <Text testID="picture" {...(color ? { color } : {})} />
)) as typeof Copy;

const button = () => screen.getByRole('button', { name: 'Copy' });

test.each([1, 2])('it has no ground, and 48 to touch with letters of %i', (letters) => {
  jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(letters);
  renderThemed(
    <QuietButton icon={Copy} onPress={nothing}>
      Copy
    </QuietButton>,
  );
  expect(button()).toHaveStyle({ backgroundColor: 'transparent', minHeight: 40 });
  expect(button()).toHaveProp('hitSlop', 4);
});

test('its words have the color of a text, and its picture lights up while it is touched', () => {
  renderThemed(
    <QuietButton icon={Picture} onPress={nothing}>
      Copy
    </QuietButton>,
  );
  const drawn = () => screen.getByTestId('picture', { includeHiddenElements: true });
  expect(screen.getByText('Copy')).toHaveStyle({ color: themes.dark.color });
  expect(drawn()).toHaveStyle({ color: themes.dark.textQuiet });
  fireEvent(button(), 'pressIn');
  expect(screen.getByText('Copy')).toHaveStyle({ color: themes.dark.color });
  expect(drawn()).toHaveStyle({ color: themes.dark.color });
  fireEvent(button(), 'pressOut');
  expect(drawn()).toHaveStyle({ color: themes.dark.textQuiet });
});

test('it keeps the room of its longest words, which nobody hears', () => {
  renderThemed(
    <QuietButton icon={Copy} others={['Copy', 'Copied']} onPress={nothing}>
      Copy
    </QuietButton>,
  );
  expect(button()).toBeOnTheScreen();
  expect(screen.queryByText('Copied')).toBeNull();
  expect(screen.getByText('Copied', { includeHiddenElements: true })).toBeOnTheScreen();
});
