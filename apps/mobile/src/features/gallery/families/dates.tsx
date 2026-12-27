import { Calendar } from '@tsynapse/ui/dates/calendar';
import { Clock } from '@tsynapse/ui/dates/clock';
import { DateField } from '@tsynapse/ui/dates/date-field';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { nothingHappens, type Family, type ShownProps } from '../specimen';
import { moreDates } from './more-dates';

const aDay = '2026-12-26';
const aTime = '07:30';
const thisWinter = { earliest: '2026-12-10', latest: '2027-02-20' };
const always = 'a day or a time is picked at once, so nothing is on its way';

function Days({ data }: ShownProps) {
  const [day, setDay] = useState<string | undefined>(aDay);
  return (
    <YStack gap="$4">
      <DateField label="First day" hint={data.line} value={day} onChange={setDay} />
      <DateField
        canBeEmpty
        label="Last day"
        hint="From 10 December to 20 February, or none"
        value={day}
        onChange={setDay}
        {...thisWinter}
      />
    </YStack>
  );
}

function Times({ data }: ShownProps) {
  const [time, setTime] = useState<string | undefined>(aTime);
  const [hour, setHour] = useState<string | undefined>('04:00');
  return (
    <YStack gap="$4">
      <TimeField label="Time" hint={data.line} value={time} onChange={setTime} />
      <TimeField wholeHours label="Every night at" value={hour} onChange={setHour} />
    </YStack>
  );
}

function OneMonth() {
  const [day, setDay] = useState(aDay);
  return <Calendar label="Day" value={day} onChange={setDay} {...thisWinter} />;
}

function OneClock() {
  const [time, setTime] = useState(aTime);
  return <Clock label="Time" value={time} onChange={setTime} />;
}

export const dates: Family = {
  title: 'Dates and times',
  folder: 'dates',
  specimens: [
    {
      name: 'DateField',
      also: ['PickerSheet'],
      Shown: Days,
      states: {
        disabled: () => <DateField disabled label="Day" value={aDay} onChange={nothingHappens} />,
        busy: () => <DateField busy label="Day" value={aDay} onChange={nothingHappens} />,
        error: ({ data }) => (
          <DateField label="Day" error={data.problem} value={aDay} onChange={nothingHappens} />
        ),
        empty: () => <DateField label="Day" value={undefined} onChange={nothingHappens} />,
      },
    },
    {
      name: 'TimeField',
      Shown: Times,
      states: {
        disabled: () => <TimeField disabled label="Time" value={aTime} onChange={nothingHappens} />,
        busy: () => <TimeField busy label="Time" value={aTime} onChange={nothingHappens} />,
        error: ({ data }) => (
          <TimeField label="Time" error={data.problem} value={aTime} onChange={nothingHappens} />
        ),
        empty: () => <TimeField label="Time" value={undefined} onChange={nothingHappens} />,
      },
    },
    {
      name: 'Calendar',
      Shown: OneMonth,
      states: {
        disabled: () => <Calendar disabled label="Day" value={aDay} onChange={nothingHappens} />,
        busy: always,
        error: 'the field around it says what is wrong',
        empty: () => <Calendar label="Day" value={undefined} onChange={nothingHappens} />,
      },
    },
    {
      name: 'Clock',
      Shown: OneClock,
      states: {
        disabled: () => <Clock disabled label="Time" value={aTime} onChange={nothingHappens} />,
        busy: always,
        error: 'the field around it says what is wrong',
        empty: () => <Clock label="Time" value={undefined} onChange={nothingHappens} />,
      },
    },
    ...moreDates,
  ],
};
