import { t } from '@lingui/core/macro';
import { CalendarCheck2 } from '@tamagui/lucide-icons';

import { asDays, countOfDays } from './parts/moments';
import type { LoadChoosing } from './parts/pick';
import { PickerField, type FieldOf } from './parts/picker-field';
import type { DayLimits } from './parts/writings';

const loadChoosing: LoadChoosing = async () => (await import('./parts/choosing')).ChooseDays;

export function DaysField({
  value,
  onChange,
  ...field
}: Omit<FieldOf<readonly string[]>, 'changes'> & DayLimits) {
  return (
    <PickerField
      {...field}
      icon={CalendarCheck2}
      nothing={t`No days chosen`}
      writing={asDays}
      isTyped={false}
      closesAtOnce={false}
      value={value.length > 0 ? value.join(',') : undefined}
      inWords={(days) => `${countOfDays(days)}: ${asDays.shown(days)}`}
      noteOf={(days) => (days ? countOfDays(days) : t`Choose one day or more`)}
      loadChoosing={loadChoosing}
      onChange={(days) => onChange(days?.split(',') ?? [])}
    />
  );
}
