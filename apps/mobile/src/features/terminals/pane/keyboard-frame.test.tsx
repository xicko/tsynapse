import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text, View } from 'react-native';

import { KeyboardFrame } from './keyboard-frame';

test('the keyboard is measured from where the frame is in the window', () => {
  jest
    .spyOn(View.prototype, 'measureInWindow')
    .mockImplementation((report) => report(0, 143, 400, 800));
  render(
    <KeyboardFrame>
      <Text>keys</Text>
    </KeyboardFrame>,
  );
  const frame = screen.root;
  fireEvent(frame, 'layout', { nativeEvent: { layout: { x: 0, y: 12, width: 400, height: 800 } } });
  expect(frame).toHaveProp('keyboardVerticalOffset', 131);
});
