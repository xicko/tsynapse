import { screen } from '@testing-library/react-native';
import { StyleSheet } from 'react-native';

import { renderInApp } from '@/testing/render-in-app';

import { MultilineField } from './multiline-field';

test('the field has no fixed number of lines, so it grows with its text', () => {
  renderInApp(<MultilineField label="Message" value={'a\nb\nc'} minH={44} tallest={160} />);
  const field = screen.getByLabelText('Message');
  expect(field.props).toMatchObject({ multiline: true });
  expect(field.props['numberOfLines']).toBeUndefined();
  expect(StyleSheet.flatten(field.props['style'])).toMatchObject({
    height: 'auto',
    minHeight: 44,
    maxHeight: 160,
  });
});
