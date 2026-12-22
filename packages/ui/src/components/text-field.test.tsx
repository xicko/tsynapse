import { fireEvent, screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { TextField } from './text-field';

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
