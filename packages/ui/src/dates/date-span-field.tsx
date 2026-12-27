import { CalendarRange } from '@tamagui/lucide-icons';

import { dayInWords } from './parts/day-text';
import type { LoadChoosing } from './parts/pick';
import { PickerField, type FieldOf } from './parts/picker-field';
import {
  asDateSpan,
  dateSpanOf,
  dateSpanText,
  howManyDays,
  problemInDates,
  type DateSpan,
} from './parts/spans';
import type { DayLimits } from './parts/writings';

export type { DateSpan };

const loadChoosing: LoadChoosing = async () => (await import('./parts/choose-span')).ChooseDates;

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
      nothing="No days chosen"
      writing={asDateSpan}
      closesAtOnce={false}
      value={value && dateSpanText(value)}
      inWords={(span) => span.split('/').map(dayInWords).join(' to ')}
      noteOf={howManyDays}
      loadChoosing={loadChoosing}
      earliest={earliest}
      latest={latest}
      problemOf={problemInDates({ earliest, latest })}
      onChange={(span) => onChange(dateSpanOf(span))}
    />
  );
}
