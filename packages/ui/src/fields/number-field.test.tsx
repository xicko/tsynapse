import { fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';

import { holdsTypedText } from '../components/typed-texts';
import { renderThemed } from '../testing/render';
import { NumberField } from './number-field';
import { readNumber, writeNumber } from './parts/number-text';

type DayProps = { readonly first: number | undefined; readonly told: jest.Mock };

function Day({ first, told }: DayProps) {
  const [day, setDay] = useState(first);
  return (
    <NumberField
      label="Day"
      least={1}
      most={31}
      value={day}
      onChange={(next) => {
        told(next);
        setDay(next);
      }}
    />
  );
}

function show(first: number | undefined) {
  const told = jest.fn();
  renderThemed(<Day first={first} told={told} />);
  return told;
}

const field = () => screen.getByLabelText('Day');
const button = (name: string) => screen.getByRole('button', { name: `${name}: Day` });

test('the buttons go one step and stop at both ends', () => {
  const told = show(30);
  fireEvent.press(button('More'));
  expect(field()).toHaveDisplayValue('31');
  expect(button('More')).toBeDisabled();
  fireEvent.press(button('Less'));
  expect(told.mock.calls).toEqual([[31], [30]]);
});

test('a plain number has no comma and no buttons', () => {
  renderThemed(<NumberField isPlain label="Port" value={2222} onChange={jest.fn()} />);
  expect(screen.getByLabelText('Port')).toHaveDisplayValue('2222');
  expect(screen.queryByRole('button')).toBeNull();
});

test('an empty number starts at the first one that is allowed', () => {
  const told = show(undefined);
  fireEvent.press(button('More'));
  expect(told.mock.calls).toEqual([[1]]);
});

test('what is out of the limits is never handed on, and is said when the field is left', () => {
  const told = show(12);
  fireEvent.changeText(field(), '45');
  expect(told).toHaveBeenLastCalledWith(undefined);
  expect(field()).toHaveDisplayValue('45');
  expect(screen.queryByText('From 1 to 31')).toBeNull();
  fireEvent(field(), 'blur');
  expect(screen.getByText('From 1 to 31')).toBeOnTheScreen();
  fireEvent.changeText(field(), '4');
  expect(told).toHaveBeenLastCalledWith(4);
  fireEvent.changeText(field(), '4.5');
  fireEvent(field(), 'blur');
  expect(screen.getByText('A whole number')).toBeOnTheScreen();
  fireEvent.press(button('Less'));
  expect(field()).toHaveDisplayValue('4');
});

test.each([
  ['1284', 1284],
  ['1,284', 1284],
  ['12,345,678.5', 12_345_678.5],
  ['1 284', 1284],
  ['1,5', 1.5],
  ['.5', 0.5],
  ['−3', -3],
  ['', undefined],
  ['12a', undefined],
  ['1.2.3', undefined],
  ['1,28,4', undefined],
])('%j is read as %j', (text, value) => {
  expect(readNumber(text)).toBe(value);
});

test.each([
  [0, '0'],
  [1284, '1,284'],
  [-12_345_678.25, '-12,345,678.25'],
])('%d is written as %s', (value, text) => {
  expect(writeNumber(value)).toBe(text);
  expect(readNumber(text)).toBe(value);
});

test('a number that was typed stays known as typed until it is as it was', () => {
  show(30);
  expect(holdsTypedText()).toBe(false);
  fireEvent.changeText(field(), '12');
  fireEvent(field(), 'blur');
  expect(holdsTypedText()).toBe(true);
  fireEvent.changeText(field(), '30');
  expect(holdsTypedText()).toBe(false);
});
