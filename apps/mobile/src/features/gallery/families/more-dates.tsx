import { DateSpanField, type DateSpan } from '@tsynapse/ui/dates/date-span-field';
import { DaysCalendar } from '@tsynapse/ui/dates/days-calendar';
import { DaysField } from '@tsynapse/ui/dates/days-field';
import { MomentField } from '@tsynapse/ui/dates/moment-field';
import { MomentSpanField, type MomentSpan } from '@tsynapse/ui/dates/moment-span-field';
import { MonthField } from '@tsynapse/ui/dates/month-field';
import { Months } from '@tsynapse/ui/dates/months';
import { SpanCalendar } from '@tsynapse/ui/dates/span-calendar';
import { TimeSpanField, type TimeSpan } from '@tsynapse/ui/dates/time-span-field';
import { useState } from 'react';

import { nothingHappens, type Family, type ShownProps } from '../specimen';

const aMonth = '2026-12';
const aMoment = '2026-12-26T07:30';
const someDays = ['2026-12-23', '2026-12-26', '2026-12-28'];
const someWeeks: DateSpan = { first: '2026-12-22', last: '2027-01-03' };
const sinceThen: MomentSpan = { from: '2026-12-26T18:00' };
const aWeek = { label: 'Christmas', span: { from: '2026-12-24', until: '2026-12-26' } };
const aNight: TimeSpan = { from: '22:00', to: '07:00' };
const always = 'a day is picked at once, so nothing is on its way';
const saidAround = 'the field around it says what is wrong';

function OneMoment({ data }: ShownProps) {
  const [moment, setMoment] = useState<string | undefined>(aMoment);
  return (
    <MomentField canBeEmpty label="Start" hint={data.line} value={moment} onChange={setMoment} />
  );
}

function SinceThen({ data }: ShownProps) {
  const [span, setSpan] = useState(sinceThen);
  return (
    <MomentSpanField
      label="Time range"
      hint={data.line}
      value={span}
      quick={[aWeek]}
      onChange={setSpan}
    />
  );
}

function OneMonthField({ data }: ShownProps) {
  const [month, setMonth] = useState<string | undefined>(aMonth);
  return <MonthField label="Month" hint={data.line} value={month} onChange={setMonth} />;
}

function SeveralDays({ data }: ShownProps) {
  const [days, setDays] = useState<readonly string[]>(someDays);
  return <DaysField canBeEmpty label="Days" hint={data.line} value={days} onChange={setDays} />;
}

function Weeks({ data }: ShownProps) {
  const [span, setSpan] = useState<DateSpan | undefined>(someWeeks);
  return <DateSpanField canBeEmpty label="Away" hint={data.line} value={span} onChange={setSpan} />;
}

function Night({ data }: ShownProps) {
  const [span, setSpan] = useState<TimeSpan | undefined>(aNight);
  return <TimeSpanField label="Quiet" hint={data.line} value={span} onChange={setSpan} />;
}

function TwelveMonths() {
  const [month, setMonth] = useState(aMonth);
  return <Months label="Month" value={month} latest="2027-06" onChange={setMonth} />;
}

function DaysToChoose() {
  const [days, setDays] = useState<readonly string[]>(someDays);
  return <DaysCalendar label="Days" value={days} onChange={setDays} />;
}

function SpanToChoose() {
  const [span, setSpan] = useState(someWeeks);
  return <SpanCalendar label="Away" value={span} onChange={setSpan} />;
}

export const moreDates: Family['specimens'] = [
  {
    name: 'MomentField',
    Shown: OneMoment,
    states: {
      disabled: () => (
        <MomentField disabled label="Start" value={aMoment} onChange={nothingHappens} />
      ),
      busy: () => <MomentField busy label="Start" value={aMoment} onChange={nothingHappens} />,
      error: ({ data }) => (
        <MomentField label="Start" error={data.problem} value={aMoment} onChange={nothingHappens} />
      ),
      empty: () => <MomentField label="Start" value={undefined} onChange={nothingHappens} />,
    },
  },
  {
    name: 'MomentSpanField',
    Shown: SinceThen,
    states: {
      disabled: () => (
        <MomentSpanField disabled label="Sent" value={sinceThen} onChange={nothingHappens} />
      ),
      busy: () => <MomentSpanField busy label="Sent" value={sinceThen} onChange={nothingHappens} />,
      error: ({ data }) => (
        <MomentSpanField
          label="Sent"
          error={data.problem}
          value={sinceThen}
          onChange={nothingHappens}
        />
      ),
      empty: () => <MomentSpanField label="Sent" value={{}} onChange={nothingHappens} />,
    },
  },
  {
    name: 'DateSpanField',
    Shown: Weeks,
    states: {
      disabled: () => (
        <DateSpanField disabled label="Away" value={someWeeks} onChange={nothingHappens} />
      ),
      busy: () => <DateSpanField busy label="Away" value={someWeeks} onChange={nothingHappens} />,
      error: ({ data }) => (
        <DateSpanField
          label="Away"
          error={data.problem}
          value={someWeeks}
          onChange={nothingHappens}
        />
      ),
      empty: () => <DateSpanField label="Away" value={undefined} onChange={nothingHappens} />,
    },
  },
  {
    name: 'TimeSpanField',
    Shown: Night,
    states: {
      disabled: () => (
        <TimeSpanField disabled label="Quiet" value={aNight} onChange={nothingHappens} />
      ),
      busy: () => <TimeSpanField busy label="Quiet" value={aNight} onChange={nothingHappens} />,
      error: ({ data }) => (
        <TimeSpanField
          label="Quiet"
          error={data.problem}
          value={aNight}
          onChange={nothingHappens}
        />
      ),
      empty: () => <TimeSpanField label="Quiet" value={undefined} onChange={nothingHappens} />,
    },
  },
  {
    name: 'DaysField',
    Shown: SeveralDays,
    states: {
      disabled: () => (
        <DaysField disabled label="Days" value={someDays} onChange={nothingHappens} />
      ),
      busy: () => <DaysField busy label="Days" value={someDays} onChange={nothingHappens} />,
      error: ({ data }) => (
        <DaysField label="Days" error={data.problem} value={someDays} onChange={nothingHappens} />
      ),
      empty: () => <DaysField label="Days" value={[]} onChange={nothingHappens} />,
    },
  },
  {
    name: 'MonthField',
    Shown: OneMonthField,
    states: {
      disabled: () => (
        <MonthField disabled label="Month" value={aMonth} onChange={nothingHappens} />
      ),
      busy: () => <MonthField busy label="Month" value={aMonth} onChange={nothingHappens} />,
      error: ({ data }) => (
        <MonthField label="Month" error={data.problem} value={aMonth} onChange={nothingHappens} />
      ),
      empty: () => <MonthField label="Month" value={undefined} onChange={nothingHappens} />,
    },
  },
  {
    name: 'SpanCalendar',
    Shown: SpanToChoose,
    states: {
      disabled: () => (
        <SpanCalendar disabled label="Away" value={someWeeks} onChange={nothingHappens} />
      ),
      busy: always,
      error: saidAround,
      empty: () => <SpanCalendar label="Away" value={undefined} onChange={nothingHappens} />,
    },
  },
  {
    name: 'DaysCalendar',
    Shown: DaysToChoose,
    states: {
      disabled: () => (
        <DaysCalendar disabled label="Days" value={someDays} onChange={nothingHappens} />
      ),
      busy: always,
      error: saidAround,
      empty: () => <DaysCalendar label="Days" value={[]} onChange={nothingHappens} />,
    },
  },
  {
    name: 'Months',
    Shown: TwelveMonths,
    states: {
      disabled: () => <Months disabled label="Month" value={aMonth} onChange={nothingHappens} />,
      busy: always,
      error: saidAround,
      empty: () => <Months label="Month" value={undefined} onChange={nothingHappens} />,
    },
  },
];
