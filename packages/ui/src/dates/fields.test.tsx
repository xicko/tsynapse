import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { useState } from 'react';
import { Dimensions } from 'react-native';

import { renderThemed } from '../testing/render';
import { WithSheets } from '../testing/sheets';
import { DateField } from './date-field';
import { TimeField } from './time-field';

type Kind = typeof DateField | typeof TimeField;
type ShownProps = {
  readonly Field: Kind;
  readonly first: string | undefined;
  readonly told: jest.Mock;
};

function Shown({ Field, first, told }: ShownProps) {
  const [value, setValue] = useState(first);
  return (
    <WithSheets>
      <Field
        canBeEmpty
        label="When"
        value={value}
        earliest="2031-12-10"
        onChange={(next) => {
          told(next);
          setValue(next);
        }}
      />
    </WithSheets>
  );
}

async function open(Field: Kind, first: string | undefined, name: string) {
  const told = jest.fn();
  renderThemed(<Shown Field={Field} first={first} told={told} />);
  fireEvent.press(screen.getByRole('button', { name }));
  await screen.findByRole('button', { name: 'Done' });
  return told;
}

test('a day is chosen with one press, also in another month', async () => {
  const told = await open(DateField, '2031-12-26', 'When, Friday, 26 December 2031');
  expect(screen.getByRole('button', { name: 'Friday, 26 December 2031' })).toBeSelected();
  expect(screen.getByRole('button', { name: 'Tuesday, 9 December 2031' })).toBeDisabled();
  expect(screen.getByRole('button', { name: 'The month before' })).toBeDisabled();
  fireEvent.press(screen.getByRole('button', { name: 'The month after' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Saturday, 31 January 2032' }));
  await waitFor(() => expect(told.mock.calls).toEqual([['2032-01-31']]));
  expect(
    await screen.findByRole('button', { name: 'When, Saturday, 31 January 2032' }),
  ).toBeOnTheScreen();
});

test('the written day is as high as its text when that is large', async () => {
  await open(DateField, '2031-12-26', 'When, Friday, 26 December 2031');
  expect(screen.getByLabelText('Write when')).toHaveStyle({ height: 'auto', minHeight: 44 });
});

test('a month far away is two presses away', async () => {
  await open(DateField, '2031-12-26', 'When, Friday, 26 December 2031');
  fireEvent.press(screen.getByRole('button', { name: /^December 2031/ }));
  expect(await screen.findByRole('radio', { name: 'November 2031' })).toBeDisabled();
  fireEvent.press(screen.getByRole('button', { name: 'The year after' }));
  fireEvent.press(await screen.findByRole('radio', { name: 'February 2032' }));
  expect(await screen.findByRole('button', { name: 'Sunday, 29 February 2032' })).toBeOnTheScreen();
});

test('a time is an hour and a minute, or typed to the minute', async () => {
  const told = await open(TimeField, undefined, 'When, No time chosen');
  expect(screen.getByRole('button', { name: 'Done' })).toBeDisabled();
  fireEvent.press(screen.getByRole('radio', { name: '19:00' }));
  fireEvent.press(screen.getByRole('radio', { name: '45 minutes past' }));
  expect(screen.getByLabelText('Write when')).toHaveDisplayValue('19:45');
  fireEvent.changeText(screen.getByLabelText('Write when'), '7:47 pm');
  fireEvent.press(screen.getByRole('button', { name: 'Done' }));
  await waitFor(() => expect(told.mock.calls).toEqual([['19:47']]));
});

test('what cannot be read stays to be corrected and is never handed on', async () => {
  const told = await open(DateField, '2031-12-26', 'When, Friday, 26 December 2031');
  const typed = screen.getByLabelText('Write when');
  fireEvent.changeText(typed, '12/11/2031');
  expect(screen.getByRole('button', { name: 'Done' })).toBeDisabled();
  fireEvent(typed, 'blur');
  expect(await screen.findByText('Write it as 26 Dec 2026')).toBeOnTheScreen();
  expect(typed).toHaveDisplayValue('12/11/2031');
  fireEvent.changeText(typed, '1 Dec 2031');
  expect(await screen.findByText('Not before Wed 10 Dec 2031')).toBeOnTheScreen();
  expect(told).not.toHaveBeenCalled();
  fireEvent.press(screen.getByRole('button', { name: 'Clear' }));
  await waitFor(() => expect(told.mock.calls).toEqual([[undefined]]));
});

test('the month stays whole in large text, with a short name', async () => {
  const usual = Dimensions.get('window');
  Dimensions.set({ window: { ...usual, fontScale: 2 } });
  await open(DateField, '2031-12-26', 'When, Friday, 26 December 2031');
  expect(screen.getByText('Dec 2031')).toBeOnTheScreen();
  expect(
    screen.getByRole('button', { name: 'December 2031. Choose another month' }),
  ).toBeOnTheScreen();
  Dimensions.set({ window: usual });
});
