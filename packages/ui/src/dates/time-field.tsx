import { Clock } from '@tamagui/lucide-icons';

import type { LoadChoosing } from './parts/pick';
import { PickerField, type PickerFieldProps } from './parts/picker-field';
import { asClock, asHour, notAnHour } from './parts/writings';

const loadTime: LoadChoosing = async () => (await import('./parts/choose-time')).ChooseTime;
const loadHour: LoadChoosing = async () => (await import('./parts/choose-time')).ChooseHour;

const anyTime = { writing: asClock, closesAtOnce: false, loadChoosing: loadTime } as const;
const onlyHours = {
  writing: asHour,
  closesAtOnce: true,
  loadChoosing: loadHour,
  problemOf: notAnHour,
} as const;

type TimeFieldProps = PickerFieldProps & { readonly wholeHours?: boolean };

export function TimeField({ wholeHours = false, ...field }: TimeFieldProps) {
  return (
    <PickerField
      {...field}
      {...(wholeHours ? onlyHours : anyTime)}
      icon={Clock}
      nothing="No time chosen"
      inWords={asClock.shown}
    />
  );
}
