import { screen, userEvent } from '@testing-library/react-native';
import { PixelRatio, StyleSheet, View, type ViewProps } from 'react-native';

import { inTheme, renderThemed } from '../testing/render';
import { themes } from '../theme/themes';
import { Button } from './button';

const button = () => screen.getByRole('button', { name: 'Save' });

afterEach(() => jest.restoreAllMocks());

test('a tap calls the handler once', async () => {
  const save = jest.fn();
  renderThemed(<Button onPress={save}>Save</Button>);
  await userEvent.press(button());
  expect(save).toHaveBeenCalledTimes(1);
});

test.each([{ busy: true }, { disabled: true }])('cannot be pressed while %j', async (state) => {
  const save = jest.fn();
  renderThemed(
    <Button {...state} onPress={save}>
      Save
    </Button>,
  );
  await userEvent.press(button());
  expect(save).not.toHaveBeenCalled();
  expect(button()).toBeDisabled();
});

test.each([{}, { busy: true }])('shows where a button without a fill ends, %j', (state) => {
  renderThemed(
    <Button look="outline" {...state}>
      Save
    </Button>,
  );
  expect(button()).toHaveStyle({
    borderTopWidth: 1,
    borderTopColor: themes.dark.borderButton,
    backgroundColor: 'transparent',
    minHeight: 44,
  });
});

test('a card that is a button has the line that every card has', () => {
  renderThemed(<Button borderColor="$borderCard">Save</Button>);
  expect(button()).toHaveStyle({
    borderTopWidth: 1,
    borderTopColor: themes.dark.borderColor,
  });
});

test('shows what is chosen by an edge, not only by a color of the ground', () => {
  renderThemed(<Button look="selected">Save</Button>);
  expect(button()).toHaveStyle({
    borderTopWidth: 1,
    borderTopColor: themes.dark.accentText,
  });
});

test.each([
  ['outline', 2],
  ['secondary', 1],
] as const)('gives long words in the look %s %i lines', (look, lines) => {
  jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(1);
  renderThemed(<Button look={look}>Save</Button>);
  expect(screen.getByText('Save')).toHaveProp('numberOfLines', lines);
});

test.each([
  ['alone', {}, 'Save'],
  ['in a small button', { size: '$3' }, 'Save'],
  ['under the ring', { busy: true }, 'Save'],
  ['in a part of its own', {}, <Button.Text key="words">Save</Button.Text>],
] as const)('writes its words in a size and weight that can be read, %s', (_, props, words) => {
  renderThemed(<Button {...props}>{words}</Button>);
  expect(screen.getByText('Save', { includeHiddenElements: true })).toHaveStyle({
    fontSize: 15,
    lineHeight: 22,
    fontFamily: 'Inter_500Medium',
  });
});

test('takes another size and weight for its words', () => {
  renderThemed(
    <Button fontSize="$2" fontWeight="600">
      Save
    </Button>,
  );
  expect(screen.getByText('Save')).toHaveStyle({ fontSize: 14, fontFamily: 'Inter_600SemiBold' });
});

const Picture = ({ size }: { readonly size?: number }) => (
  <View testID="picture" style={{ width: size }} />
);
const pictureWidth = () => {
  const { style } = screen.getByTestId('picture').props as ViewProps;
  return StyleSheet.flatten(style)?.width;
};

test('a busy button tells it, keeps its word and has a ring in the place of its picture', () => {
  const { rerender } = renderThemed(<Button icon={Picture}>Save</Button>);
  const width = pictureWidth();
  expect(width).toBeCloseTo(18);
  expect(width).toBeGreaterThan(0);
  rerender(
    inTheme(
      <Button busy icon={Picture}>
        Save
      </Button>,
    ),
  );
  expect(button()).toBeBusy();
  expect(screen.getByText('Save')).toBeVisible();
  expect(pictureWidth()).toBe(width);
  expect(screen.getByTestId('picture')).not.toBeVisible();
});

test.each([['Save'], [['Save ', 2]]])('without a picture the ring lies over %j', (words) => {
  renderThemed(<Button busy>{words}</Button>);
  expect(screen.getByRole('button')).toBeBusy();
  expect(screen.getByText(/^Save/)).not.toBeVisible();
});
