import { screen, userEvent } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { Button } from './button';

const button = () => screen.getByRole('button', { name: 'Save' });

test('a tap calls the handler once', async () => {
  const save = jest.fn();
  renderThemed(<Button onPress={save}>Save</Button>);
  await userEvent.press(button());
  expect(save).toHaveBeenCalledTimes(1);
});

test.each([{ busy: true }, { disabled: true }])('cannot be pressed while %j', async (state) => {
  const save = jest.fn();
  renderThemed(
    <Button {...state} onPress={save}>
      Save
    </Button>,
  );
  await userEvent.press(button());
  expect(save).not.toHaveBeenCalled();
  expect(button()).toBeDisabled();
});

test('tells a screen reader that it is busy', () => {
  renderThemed(<Button busy>Save</Button>);
  expect(button()).toBeBusy();
});
