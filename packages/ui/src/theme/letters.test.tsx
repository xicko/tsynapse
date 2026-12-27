import { screen } from '@testing-library/react-native';
import { PixelRatio } from 'react-native';

import { Button, type ButtonProps } from '../components/button';
import { Text } from '../components/text';
import { renderThemed } from '../testing/render';

const letters = (growth: number) => jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(growth);

afterEach(() => jest.restoreAllMocks());

const buttonWith = (props: ButtonProps) => {
  renderThemed(<Button {...props}>Save</Button>);
  return screen.getByRole('button', { name: 'Save' });
};

const looks = [{}, { look: 'primary' }, { height: '$6' }, { height: 'auto' }] as const;

test.each(looks)('a button grows with large letters, %j', (look) => {
  letters(2);
  const button = buttonWith(look);
  expect(button).toHaveStyle({ height: 'auto', maxWidth: '100%' });
  expect(screen.getByText('Save')).toHaveProp('numberOfLines', 4);
});

test.each([0.85, 1, 1.15])('a button keeps its height with letters of %d', (growth) => {
  letters(growth);
  expect(buttonWith({ look: 'primary' })).toHaveStyle({ height: 44 });
});

test.each([
  { growth: 1, lines: 2, shown: 2 },
  { growth: 1.3, lines: 2, shown: 3 },
  { growth: 2, lines: 3, shown: 6 },
  { growth: 3, lines: 2, shown: 4 },
  { growth: 2, lines: 1, shown: 1 },
])('a text of $lines lines gets $shown with letters of $growth', ({ growth, lines, shown }) => {
  letters(growth);
  renderThemed(<Text numberOfLines={lines}>Some words</Text>);
  expect(screen.getByText('Some words')).toHaveProp('numberOfLines', shown);
});
