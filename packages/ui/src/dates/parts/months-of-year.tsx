import { shortMonths } from '../names';

import { ChoiceGrid } from './choice-grid';
import { monthInWords, monthText, thisMonth } from './day-text';
import type { DayLimits } from './writings';

type MonthsOfYearProps = DayLimits & {
  readonly label: string;
  readonly year: number;
  readonly chosen: string | undefined;
  readonly disabled: boolean;
  readonly onChoose: (month: string) => void;
};

export function MonthsOfYear({
  label,
  year,
  chosen,
  earliest = '',
  latest,
  disabled,
  onChoose,
}: MonthsOfYearProps) {
  const today = thisMonth();
  const placeOf = (month: string | undefined) =>
    month?.startsWith(`${year}-`) ? Number(month.slice(5, 7)) : undefined;
  const isOff = (month: string) =>
    disabled || month < earliest.slice(0, 7) || (latest ? month > latest.slice(0, 7) : false);
  return (
    <ChoiceGrid
      label={label}
      columns={3}
      chosen={placeOf(chosen)}
      marked={placeOf(today)}
      choices={shortMonths.map((text, place) => ({
        value: place + 1,
        text,
        said: monthInWords(year, place + 1),
        disabled: isOff(monthText(year, place + 1)),
      }))}
      onChoose={(place) => onChoose(monthText(year, place))}
    />
  );
}
