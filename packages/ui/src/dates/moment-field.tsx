import { CalendarClock } from '@tamagui/lucide-icons';

import { dayInWords } from './parts/day-text';
import { asMoment, outsideMoments } from './parts/moments';
import type { LoadChoosing } from './parts/pick';
import { PickerField, type PickerFieldProps } from './parts/picker-field';
import type { DayLimits } from './parts/writings';

const loadChoosing: LoadChoosing = async () => (await import('./parts/choose-moment')).ChooseMoment;

export function MomentField({ earliest, latest, ...field }: PickerFieldProps & DayLimits) {
  return (
    <PickerField
      {...field}
      icon={CalendarClock}
      nothing="No day and time chosen"
      writing={asMoment}
      closesAtOnce={false}
      inWords={(moment) => `${dayInWords(moment.slice(0, 10))}, ${moment.slice(11, 16)}`}
      loadChoosing={loadChoosing}
      earliest={earliest}
      latest={latest}
      problemOf={outsideMoments({ earliest, latest })}
    />
  );
}
