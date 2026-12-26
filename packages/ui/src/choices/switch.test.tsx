import { fireEvent, screen } from '@testing-library/react-native';
import { DirectionProvider } from '@tamagui/use-direction';

import { inTheme, renderThemed } from '../testing/render';
import { Switch } from './switch';

const theSwitch = () => screen.getByRole('switch', { name: 'Sound' });

test('a press asks for the other value, and a switch that is off for now asks for nothing', () => {
  const onChange = jest.fn();
  const { rerender } = renderThemed(<Switch label="Sound" value={false} onChange={onChange} />);
  expect(theSwitch()).not.toBeChecked();
  fireEvent.press(theSwitch());
  expect(onChange.mock.calls).toEqual([[true]]);
  rerender(inTheme(<Switch disabled label="Sound" value onChange={onChange} />));
  expect(theSwitch()).toBeChecked();
  expect(theSwitch()).toBeDisabled();
  fireEvent.press(theSwitch());
  expect(onChange).toHaveBeenCalledTimes(1);
});

test.each([
  ['ltr', 20],
  ['rtl', -20],
] as const)('the thumb stays inside the track when the page goes %s', (dir, translateX) => {
  renderThemed(
    <DirectionProvider dir={dir}>
      <Switch label="Sound" value onChange={jest.fn()} />
    </DirectionProvider>,
  );
  expect(JSON.stringify(screen.toJSON())).toContain(JSON.stringify({ translateX }));
});
