import { t } from '@lingui/core/macro';
import { CalendarRange } from '@tamagui/lucide-icons';

import { asMonth, outsideMonths } from './parts/moments';
import type { LoadChoosing } from './parts/pick';
import { PickerField, type PickerFieldProps } from './parts/picker-field';
import type { DayLimits } from './parts/writings';

const loadChoosing: LoadChoosing = async () => (await import('./parts/choosing')).ChooseMonth;

export function MonthField({ earliest, latest, ...field }: PickerFieldProps & DayLimits) {
  return (
    <PickerField
      {...field}
      icon={CalendarRange}
      nothing={t`No month chosen`}
      writing={asMonth}
      closesAtOnce
      inWords={asMonth.shown}
      loadChoosing={loadChoosing}
      earliest={earliest}
      latest={latest}
      problemOf={outsideMonths({ earliest, latest })}
    />
  );
}
