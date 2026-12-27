import { Clock } from '@tamagui/lucide-icons';

import type { LoadChoosing } from './parts/pick';
import { PickerField, type PickerFieldProps } from './parts/picker-field';
import { asClock } from './parts/writings';

const loadChoosing: LoadChoosing = async () => (await import('./parts/choose-time')).ChooseTime;

export function TimeField(field: PickerFieldProps) {
  return (
    <PickerField
      {...field}
      icon={Clock}
      nothing="No time chosen"
      writing={asClock}
      closesAtOnce={false}
      inWords={asClock.shown}
      loadChoosing={loadChoosing}
    />
  );
}
