import { t } from '@lingui/core/macro';
import { CalendarClock } from '@tamagui/lucide-icons';

import { dayInWords } from './parts/day-text';
import { asMoment, outsideMoments } from './parts/moments';
import { pick, type LoadChoosing } from './parts/pick';
import { PickerField, type PickerFieldProps } from './parts/picker-field';
import type { DayLimits } from './parts/writings';

const loadChoosing: LoadChoosing = async () => (await import('./parts/choosing')).ChooseMoment;

type Asked = DayLimits & { readonly title: string; readonly value?: string };

export async function pickMoment({ title, value, ...limits }: Asked): Promise<string | undefined> {
  const picked = await pick(
    {
      title,
      value,
      writing: asMoment,
      isTyped: true,
      canBeEmpty: false,
      closesAtOnce: false,
      problemOf: outsideMoments(limits),
      ...limits,
    },
    loadChoosing,
  );
  return picked?.value;
}

export function MomentField({ earliest, latest, ...field }: PickerFieldProps & DayLimits) {
  return (
    <PickerField
      {...field}
      icon={CalendarClock}
      nothing={t`No day and time chosen`}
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
