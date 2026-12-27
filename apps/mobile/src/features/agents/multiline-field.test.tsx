import { screen } from '@testing-library/react-native';
import { Dimensions, StyleSheet } from 'react-native';

import { renderInApp } from '@/testing/render-in-app';

import { MultilineField } from './multiline-field';

test('the field has no fixed number of lines, so it grows with its text', () => {
  renderInApp(<MultilineField label="Message" value={'a\nb\nc'} minH={44} mostLines={6} />);
  const field = screen.getByLabelText('Message');
  expect(field.props).toMatchObject({ multiline: true });
  expect(field.props['numberOfLines']).toBeUndefined();
  expect(StyleSheet.flatten(field.props['style'])).toMatchObject({
    height: 'auto',
    minHeight: 44,
    maxHeight: 158,
  });
});

describe('the greatest height', () => {
  const usual = Dimensions.get('window');
  const fieldIn = (window: { readonly height: number; readonly fontScale: number }) => {
    Dimensions.set({ window: { ...usual, ...window } });
    renderInApp(<MultilineField label="Message" value="a" minH={44} mostLines={6} />);
    return screen.getByLabelText('Message');
  };

  afterEach(() => Dimensions.set({ window: usual }));

  test('it grows with the letters, so as many lines fit', () => {
    expect(fieldIn({ height: 800, fontScale: 2 })).toHaveStyle({ maxHeight: 290 });
  });

  test('it leaves more than half of a low window free', () => {
    expect(fieldIn({ height: 360, fontScale: 1 })).toHaveStyle({ maxHeight: 144 });
  });
});
