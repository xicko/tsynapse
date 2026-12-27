import { t } from '@lingui/core/macro';
import { CalendarRange } from '@tamagui/lucide-icons';

import type { LoadChoosing } from './parts/pick';
import { PickerField, type FieldOf } from './parts/picker-field';
import {
  asDateSpan,
  dateSpanOf,
  dateSpanText,
  datesInWords,
  howManyDays,
  problemInDates,
  type DateSpan,
} from './parts/spans';
import type { DayLimits } from './parts/writings';

export type { DateSpan };

const loadChoosing: LoadChoosing = async () => (await import('./parts/choosing')).ChooseDates;

export function DateSpanField({
  value,
  earliest,
  latest,
  onChange,
  ...field
}: FieldOf<DateSpan | undefined> & DayLimits) {
  return (
    <PickerField
      {...field}
      icon={CalendarRange}
      nothing={t`No days chosen`}
      writing={asDateSpan}
      closesAtOnce={false}
      value={value && dateSpanText(value)}
      inWords={datesInWords}
      noteOf={(span) => (span ? howManyDays(span) : t`Choose the first day, then the last one`)}
      loadChoosing={loadChoosing}
      earliest={earliest}
      latest={latest}
      problemOf={problemInDates({ earliest, latest })}
      onChange={(span) => onChange(dateSpanOf(span))}
    />
  );
}
