import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { useState, type ReactNode } from 'react';

import { renderThemed } from '../testing/render';
import { WithSheets } from '../testing/sheets';
import { DateSpanField, type DateSpan } from './date-span-field';
import { DaysField } from './days-field';
import { MomentField } from './moment-field';
import { MonthField } from './month-field';
import { TimeSpanField, type TimeSpan } from './time-span-field';

type HeldProps<Value> = {
  readonly first: Value;
  readonly told: jest.Mock;
  readonly children: (value: Value, change: (next: Value) => void) => ReactNode;
};

function Held<Value>({ first, told, children }: HeldProps<Value>) {
  const [value, setValue] = useState(first);
  const change = (next: Value) => {
    told(next);
    setValue(next);
  };
  return <WithSheets>{children(value, change)}</WithSheets>;
}

async function open<Value>(first: Value, field: HeldProps<Value>['children']) {
  const told = jest.fn();
  renderThemed(
    <Held first={first} told={told}>
      {field}
    </Held>,
  );
  fireEvent.press(screen.getByRole('button', { name: /^When, / }));
  await screen.findByRole('button', { name: 'Done' });
  return told;
}

const press = (role: 'button' | 'radio', name: string | RegExp) =>
  fireEvent.press(screen.getByRole(role, { name }));

test('a span is two presses in any order, and only a whole one is handed on', async () => {
  const told = await open<DateSpan | undefined>(
    { first: '2031-12-01', last: '2031-12-03' },
    (value, onChange) => <DateSpanField label="When" value={value} onChange={onChange} />,
  );
  expect(screen.getByText('3 days')).toBeOnTheScreen();
  press('button', 'Friday, 26 December 2031');
  expect(screen.getByRole('button', { name: 'Done' })).toBeDisabled();
  expect(
    screen.getByRole('button', { name: 'Friday, 26 December 2031, first and last day' }),
  ).toBeSelected();
  press('button', 'Wednesday, 24 December 2031');
  expect(
    screen.getByRole('button', { name: 'Thursday, 25 December 2031, in between' }),
  ).toBeOnTheScreen();
  press('button', 'Done');
  await waitFor(() =>
    expect(told.mock.calls).toEqual([[{ first: '2031-12-24', last: '2031-12-26' }]]),
  );
});

test('a span reaches into the next month and stays there', async () => {
  const told = await open<DateSpan | undefined>(undefined, (value, onChange) => (
    <DateSpanField
      label="When"
      value={value}
      earliest="2031-12-10"
      latest="2032-02-20"
      onChange={onChange}
    />
  ));
  press('button', 'Friday, 26 December 2031');
  expect(screen.getByText('Choose the first day, then the last one')).toBeOnTheScreen();
  press('button', 'The month after');
  fireEvent.press(await screen.findByRole('button', { name: 'Saturday, 3 January 2032' }));
  expect(
    await screen.findByRole('button', { name: 'Saturday, 3 January 2032, last day' }),
  ).toBeSelected();
  press('button', 'Done');
  await waitFor(() =>
    expect(told.mock.calls).toEqual([[{ first: '2031-12-26', last: '2032-01-03' }]]),
  );
});

test('an earlier second time is the next day, and the same time twice is no span', async () => {
  const told = await open<TimeSpan | undefined>(undefined, (value, onChange) => (
    <TimeSpanField label="When" value={value} onChange={onChange} />
  ));
  press('radio', '22:00');
  press('radio', 'To');
  fireEvent.press(await screen.findByRole('radio', { name: '22:00' }));
  expect(await screen.findByText('Both times are the same')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Done' })).toBeDisabled();
  press('radio', '07:00');
  expect(await screen.findByText('9 hours, until the next day')).toBeOnTheScreen();
  press('button', 'Done');
  await waitFor(() => expect(told.mock.calls).toEqual([[{ from: '22:00', to: '07:00' }]]));
  expect(
    await screen.findByRole('button', { name: 'When, 22:00 to 07:00, next day' }),
  ).toBeOnTheScreen();
});

test('a moment is a day and then a time, and is not before the earliest one', async () => {
  const told = await open<string | undefined>(undefined, (value, onChange) => (
    <MomentField label="When" value={value} earliest="2031-12-10T09:30" onChange={onChange} />
  ));
  press('button', 'Wednesday, 10 December 2031');
  fireEvent.press(await screen.findByRole('radio', { name: '09:00' }));
  expect(await screen.findByText('Not before Wed 10 Dec 2031, 09:30')).toBeOnTheScreen();
  press('radio', '45 minutes past');
  press('button', 'Done');
  await waitFor(() => expect(told.mock.calls).toEqual([['2031-12-10T09:45']]));
});

test('several days are switched on and off, and all of them can go', async () => {
  const told = await open<readonly string[]>(['2031-12-26'], (value, onChange) => (
    <DaysField canBeEmpty label="When" value={value} onChange={onChange} />
  ));
  press('button', 'Wednesday, 24 December 2031');
  press('button', 'Monday, 29 December 2031');
  press('button', 'Friday, 26 December 2031');
  expect(await screen.findByText('2 days')).toBeOnTheScreen();
  press('button', 'Done');
  await waitFor(() => expect(told.mock.calls).toEqual([[['2031-12-24', '2031-12-29']]]));
  fireEvent.press(await screen.findByRole('button', { name: /^When, 2 days: / }));
  fireEvent.press(await screen.findByRole('button', { name: 'Clear' }));
  await waitFor(() => expect(told).toHaveBeenLastCalledWith([]));
});

test('a month closes with one press, and those outside cannot be pressed', async () => {
  const told = await open<string | undefined>('2031-12', (value, onChange) => (
    <MonthField label="When" value={value} earliest="2031-11" onChange={onChange} />
  ));
  expect(screen.getByRole('radio', { name: 'October 2031' })).toBeDisabled();
  expect(screen.getByRole('button', { name: 'The year before' })).toBeDisabled();
  press('button', 'The year after');
  fireEvent.press(await screen.findByRole('radio', { name: 'February 2032' }));
  await waitFor(() => expect(told.mock.calls).toEqual([['2032-02']]));
});
