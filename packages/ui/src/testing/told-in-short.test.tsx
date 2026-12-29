import { screen } from '@testing-library/react-native';
import { Text, View } from 'react-native';

import { renderThemed } from './render';

function messageOf(expectation: () => void): string {
  try {
    expectation();
  } catch (error) {
    return error instanceof Error ? error.message : String(error);
  }
  throw new Error('This has to fail.');
}

test('a failed look at an element names it and not the whole app around it', () => {
  renderThemed(
    <View accessible role="button" aria-label="Close" onTouchEnd={() => undefined}>
      <Text>Inside</Text>
    </View>,
  );
  const button = '<View accessible={true} aria-label="Close" role="button" />';
  const all = () => screen.queryAllByRole('button');
  expect(messageOf(() => expect(all()).toHaveLength(0))).toContain(`[${button}]`);
  expect(messageOf(() => expect(all()[0]).toBeNull())).toContain(button);
  expect(messageOf(() => expect(screen.queryByText('Inside')).toBeNull())).toMatch(
    /<Text[^>]*>Inside<\/Text>/,
  );
});
