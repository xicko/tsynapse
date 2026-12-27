import { screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';

import { Text, TextPart } from './text';

test.each([
  ['the usual size', {}, 15, 22],
  ['another size', { fontSize: '$2' }, 14, 20],
  ['a line of its own', { fontSize: '$2', lineHeight: '$4' }, 14, 24],
] as const)('a text has %s and the height that belongs to it', (_, look, fontSize, lineHeight) => {
  renderThemed(<Text {...look}>Words</Text>);
  expect(screen.getByText('Words')).toHaveStyle({ fontSize, lineHeight });
});

test('a part inside of a text follows the text around it', () => {
  renderThemed(
    <Text fontSize="$2">
      Some <TextPart fontWeight="600">strong</TextPart> words
    </Text>,
  );
  expect(screen.getByText('strong')).not.toHaveStyle({ fontSize: 15 });
});
