import { fireEvent, screen } from '@testing-library/react-native';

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

test('typed text is known until the field is empty, as before or gone', () => {
  const field = (value: string) => <TextField label="Name" value={value} />;
  const { rerender, unmount } = renderThemed(field('Desk'));
  expect(holdsTypedText()).toBe(false);
  rerender(field('Desk at home'));
  expect(holdsTypedText()).toBe(true);
  rerender(field('  '));
  expect(holdsTypedText()).toBe(false);
  rerender(field('Desk'));
  expect(holdsTypedText()).toBe(false);
  rerender(field('Other'));
  expect(holdsTypedText()).toBe(true);
  unmount();
  expect(holdsTypedText()).toBe(false);
});
