import { fireEvent, screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { ChoiceGroup, MultiChoiceGroup } from './choice-group';

const days = [
  { value: 1, label: 'Mon' },
  { value: 2, label: 'Tue' },
];

test('tells which one of several choices is selected and reports another', () => {
  const onSelect = jest.fn();
  renderThemed(<ChoiceGroup label="Day" choices={days} selected={1} onSelect={onSelect} />);
  expect(screen.getByRole('radio', { name: 'Mon' })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'Tue' })).not.toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'Tue' }));
  expect(onSelect).toHaveBeenCalledWith(2);
});

test('adds and removes choices when several are allowed', () => {
  const onChange = jest.fn();
  renderThemed(<MultiChoiceGroup label="Days" choices={days} selected={[1]} onChange={onChange} />);
  fireEvent.press(screen.getByRole('checkbox', { name: 'Tue' }));
  expect(onChange).toHaveBeenLastCalledWith([1, 2]);
  fireEvent.press(screen.getByRole('checkbox', { name: 'Mon' }));
  expect(onChange).toHaveBeenLastCalledWith([]);
});

test('an error replaces the hint, and a disabled group does nothing', () => {
  const onSelect = jest.fn();
  renderThemed(
    <ChoiceGroup
      disabled
      label="Day"
      hint="One of them"
      error="Choose a day"
      choices={days}
      selected={1}
      onSelect={onSelect}
    />,
  );
  expect(screen.getByRole('alert')).toHaveTextContent('Choose a day');
  expect(screen.queryByText('One of them')).toBeNull();
  fireEvent.press(screen.getByRole('radio', { name: 'Tue' }));
  expect(onSelect).not.toHaveBeenCalled();
});
