import { t } from '@lingui/core/macro';
import { Clock } from '@tamagui/lucide-icons';

import type { LoadChoosing } from './parts/pick';
import { PickerField, type FieldOf } from './parts/picker-field';
import {
  asTimeSpan,
  howLong,
  problemInTimes,
  timeSpanOf,
  timeSpanText,
  timesInWords,
  type TimeSpan,
} from './parts/spans';

export type { TimeSpan };

const loadChoosing: LoadChoosing = async () => (await import('./parts/choosing')).ChooseTimes;

export function TimeSpanField({ value, onChange, ...field }: FieldOf<TimeSpan | undefined>) {
  return (
    <PickerField
      {...field}
      icon={Clock}
      nothing={t`No times chosen`}
      writing={asTimeSpan}
      closesAtOnce={false}
      value={value && timeSpanText(value)}
      inWords={timesInWords}
      noteOf={(span) => (span ? howLong(span) : t`Choose both times`)}
      loadChoosing={loadChoosing}
      problemOf={problemInTimes}
      onChange={(span) => onChange(timeSpanOf(span))}
    />
  );
}
