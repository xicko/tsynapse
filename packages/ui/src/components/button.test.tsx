import { screen, userEvent } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { themes } from '../theme/themes';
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

test.each([{}, { busy: true }])('shows where a button without a fill ends, %j', (state) => {
  renderThemed(
    <Button look="outline" {...state}>
      Save
    </Button>,
  );
  expect(button()).toHaveStyle({
    borderTopWidth: 1,
    borderTopColor: themes.dark.borderButton,
    backgroundColor: 'transparent',
    minHeight: 44,
  });
});

test.each([
  ['outline', 2],
  ['secondary', 1],
] as const)('gives long words in the look %s %i lines', (look, lines) => {
  renderThemed(<Button look={look}>Save</Button>);
  expect(screen.getByText('Save')).toHaveProp('numberOfLines', lines);
});

test('tells a screen reader that it is busy', () => {
  renderThemed(<Button busy>Save</Button>);
  expect(button()).toBeBusy();
});
