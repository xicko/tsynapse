import { t } from '@lingui/core/macro';
import { CalendarDays } from '@tamagui/lucide-icons';

import { dayInWords } from './parts/day-text';
import type { LoadChoosing } from './parts/pick';
import { PickerField, type PickerFieldProps } from './parts/picker-field';
import { asDay, outsideOf, type DayLimits } from './parts/writings';

const loadChoosing: LoadChoosing = async () => (await import('./parts/choosing')).ChooseDay;

export function DateField({ earliest, latest, ...field }: PickerFieldProps & DayLimits) {
  return (
    <PickerField
      {...field}
      icon={CalendarDays}
      nothing={t`No day chosen`}
      writing={asDay}
      closesAtOnce
      inWords={dayInWords}
      loadChoosing={loadChoosing}
      earliest={earliest}
      latest={latest}
      problemOf={outsideOf({ earliest, latest })}
    />
  );
}
