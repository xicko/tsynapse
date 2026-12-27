import { useState } from 'react';
import { YStack } from 'tamagui';

import { Swap } from '../components/swap';
import { thisMonth } from './parts/day-text';
import { MonthHead } from './parts/month-head';
import { MonthsOfYear } from './parts/months-of-year';
import type { DayLimits } from './parts/writings';

type MonthsProps = DayLimits & {
  readonly label: string;
  readonly value: string | undefined;
  readonly disabled?: boolean;
  readonly onChange: (month: string) => void;
};

const yearOf = (month: string) => Number(month.slice(0, 4));

export function Months({
  label,
  value,
  earliest,
  latest,
  disabled = false,
  onChange,
}: MonthsProps) {
  const [followed, setFollowed] = useState(value);
  const [year, setYear] = useState(yearOf(value ?? thisMonth()));
  if (followed !== value) {
    setFollowed(value);
    if (value) setYear(yearOf(value));
  }
  return (
    <YStack gap="$2">
      <MonthHead
        title={String(year)}
        unit="year"
        hasBefore={!earliest || year > yearOf(earliest)}
        hasAfter={!latest || year < yearOf(latest)}
        disabled={disabled}
        onBefore={() => setYear(year - 1)}
        onAfter={() => setYear(year + 1)}
      />
      <Swap quick at={String(year)}>
        <MonthsOfYear
          label={`${label}, ${year}`}
          year={year}
          chosen={value}
          earliest={earliest}
          latest={latest}
          disabled={disabled}
          onChoose={onChange}
        />
      </Swap>
    </YStack>
  );
}
