import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text, View, type HostInstance } from 'react-native';

import { KeyboardFrame } from './keyboard-frame';

test('the keyboard is measured from where the frame is in the window', () => {
  jest
    .spyOn(View.prototype as HostInstance, 'measureInWindow')
    .mockImplementation((report) => report(0, 143, 400, 800));
  render(
    <KeyboardFrame>
      <Text>keys</Text>
    </KeyboardFrame>,
  );
  fireEvent(screen.root, 'layout');
  expect(screen.UNSAFE_getAllByProps({ keyboardVerticalOffset: 143 })).not.toHaveLength(0);
});
