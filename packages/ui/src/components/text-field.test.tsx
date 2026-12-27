import { fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';

import { renderThemed } from '../testing/render';
import { TextField } from './text-field';
import { holdsTypedText } from './typed-texts';

test('an error replaces the hint', () => {
  renderThemed(<TextField label="Port" hint="1 to 65535" error="Not a port" />);
  expect(screen.getByText('Not a port')).toBeOnTheScreen();
  expect(screen.queryByText('1 to 65535')).toBeNull();
});

test('the input is found by its label', () => {
  const onChangeText = jest.fn();
  renderThemed(<TextField label="Port" onChangeText={onChangeText} />);
  fireEvent.changeText(screen.getByLabelText('Port'), '7420');
  expect(onChangeText).toHaveBeenCalledWith('7420');
});

test('the field is as high as its text when that is large', () => {
  renderThemed(<TextField label="Port" />);
  expect(screen.getByLabelText('Port')).toHaveStyle({ height: 'auto', minHeight: 44 });
});

function NameField() {
  const [value, setValue] = useState('Desk');
  return <TextField label="Name" value={value} onChangeText={setValue} />;
}

test('typed text is known until the field is empty, as before or gone', () => {
  const { unmount } = renderThemed(<NameField />);
  const type = (text: string) => fireEvent.changeText(screen.getByLabelText('Name'), text);
  expect(holdsTypedText()).toBe(false);
  type('Desk at home');
  expect(holdsTypedText()).toBe(true);
  type('  ');
  expect(holdsTypedText()).toBe(false);
  type('Desk');
  expect(holdsTypedText()).toBe(false);
  type('Other');
  expect(holdsTypedText()).toBe(true);
  unmount();
  expect(holdsTypedText()).toBe(false);
});
