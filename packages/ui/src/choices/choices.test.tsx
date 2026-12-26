import { fireEvent, screen } from '@testing-library/react-native';

import { inTheme, renderThemed } from '../testing/render';
import { Checkbox } from './checkbox';
import { ChipGroup } from './chip-group';
import { ChoiceList } from './choice-list';
import { Segments } from './segments';
import { ToggleButton } from './toggle-button';

const times = [
  { value: undefined, label: 'As the hub says' },
  { value: 7, label: 'A week' },
  { value: 30, label: 'A month', disabled: true },
];

const radio = (name: string) => screen.getByRole('radio', { name });

test.each([
  ['a list', ChoiceList],
  ['segments', Segments],
])('%s report another choice, also the one without a value, and nothing twice', (_, Choices) => {
  const onSelect = jest.fn();
  const choices = (selected: number | undefined) => (
    <Choices label="Keep" choices={times} selected={selected} onSelect={onSelect} />
  );
  const { rerender } = renderThemed(choices(undefined));
  expect(radio('As the hub says')).toBeChecked();
  fireEvent.press(radio('As the hub says'));
  fireEvent.press(radio('A month'));
  expect(radio('A month')).toBeDisabled();
  expect(onSelect).not.toHaveBeenCalled();
  fireEvent.press(radio('A week'));
  rerender(inTheme(choices(7)));
  expect(radio('A week')).toBeChecked();
  fireEvent.press(radio('As the hub says'));
  expect(onSelect.mock.calls).toEqual([[7], [undefined]]);
});

test('a choice can still be changed while the last one is saved, but not when all are off', () => {
  const onSelect = jest.fn();
  const choices = { label: 'Keep', choices: times, selected: 7, onSelect };
  const { rerender } = renderThemed(<ChoiceList busy {...choices} />);
  fireEvent.press(radio('As the hub says'));
  expect(onSelect).toHaveBeenCalledTimes(1);
  rerender(inTheme(<ChoiceList disabled {...choices} />));
  fireEvent.press(radio('As the hub says'));
  expect(onSelect).toHaveBeenCalledTimes(1);
});

test('a box that is chosen in part becomes chosen, and its explanation is read with it', () => {
  const onChange = jest.fn();
  const box = { label: 'All', explanation: '2 of 3', onChange };
  const { rerender } = renderThemed(<Checkbox {...box} value="some" />);
  expect(screen.getByRole('checkbox', { name: 'All. 2 of 3' })).toBePartiallyChecked();
  fireEvent.press(screen.getByRole('checkbox'));
  rerender(inTheme(<Checkbox {...box} value />));
  fireEvent.press(screen.getByRole('checkbox'));
  rerender(inTheme(<Checkbox {...box} disabled value />));
  fireEvent.press(screen.getByRole('checkbox'));
  expect(onChange.mock.calls).toEqual([[true], [false]]);
});

test('chips add and remove what they stand for', () => {
  const onChange = jest.fn();
  const kinds = [
    { value: 'a', label: 'Pictures' },
    { value: 'b', label: 'Texts' },
  ];
  renderThemed(<ChipGroup label="Kinds" choices={kinds} selected={['a']} onChange={onChange} />);
  fireEvent.press(screen.getByRole('checkbox', { name: 'Texts' }));
  fireEvent.press(screen.getByRole('checkbox', { name: 'Pictures', checked: true }));
  expect(onChange.mock.calls).toEqual([[['a', 'b']], [[]]]);
});

test('a phone hears that a toggle button is pressed', () => {
  const onChange = jest.fn();
  renderThemed(<ToggleButton label="New" value onChange={onChange} />);
  const button = screen.getByRole('togglebutton', { name: 'New' });
  expect(button).toHaveProp('aria-checked', true);
  fireEvent.press(button);
  expect(onChange).toHaveBeenCalledWith(false);
});
