import { screen } from '@testing-library/react-native';
import { Text } from 'tamagui';

import { renderThemed } from '../testing/render';
import { SwipeAway } from './swipe-away';

test('shows its row, and what is behind it is not read aloud', () => {
  renderThemed(
    <SwipeAway label="Delete" onAway={jest.fn()}>
      <Text>Row</Text>
    </SwipeAway>,
  );
  expect(screen.getByText('Row')).toBeOnTheScreen();
  expect(screen.queryByText('Delete')).toBeNull();
});
