import { plural, t } from '@lingui/core/macro';
import type { BackupState } from '@tsynapse/api';
import { ChoiceGroup, confirm, Group, Reveal, SwitchRow } from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { View, YStack } from 'tamagui';

import { deviceTimeZone } from '@/time/format-time';

import { hourName, hourOf, isInThisZone, withCurrent } from './backup-facts';
import { useChangeBackups } from './backup-queries';

const numbers = [3, 7, 14, 30] as const;

async function agreesToFewer(chosen: number, stored: number): Promise<boolean> {
  const over = stored - chosen;
  if (over <= 0) return true;
  return confirm({
    title: plural(chosen, { one: 'Keep only # backup?', other: 'Keep only # backups?' }),
    message: plural(over, {
      one: 'The next backup deletes the oldest one. This cannot be undone.',
      other: 'The next backup deletes the # oldest ones. This cannot be undone.',
    }),
    confirmLabel: t`Delete ${over}`,
    icon: 'delete',
    because: 'lost',
  });
}

type ScheduleProps = { readonly state: BackupState; readonly now: number };

function WhenAndHowMany({ state, now }: ScheduleProps) {
  const { mutate, isPending, variables } = useChangeBackups();
  const { hour, kept, timeZone } = { ...state, ...(isPending ? variables : {}) };
  const isHere = isInThisZone({ timeZone }, now);
  const at = hourName(hour);
  const keep = async (chosen: number) => {
    if (await agreesToFewer(chosen, state.stored ?? 0)) mutate({ kept: chosen });
  };
  return (
    <YStack gap="$4" pt="$4" px="$1">
      <TimeField
        wholeHours
        changes="when left"
        label={t`Time`}
        hint={isHere ? undefined : t`Now at ${at} in ${timeZone}`}
        value={isHere ? at : undefined}
        onChange={(time) => {
          if (time) mutate({ hour: hourOf(time), timeZone: deviceTimeZone() });
        }}
      />
      <ChoiceGroup
        label={t`Backups to keep`}
        hint={t`The last two good ones always stay.`}
        choices={withCurrent(numbers, kept).map((value) => ({ value, label: String(value) }))}
        selected={kept}
        onSelect={(chosen) => void keep(chosen)}
      />
    </YStack>
  );
}

export function BackupSchedule({ state, now }: ScheduleProps) {
  const { mutate, isPending, variables } = useChangeBackups();
  const enabled = (isPending ? variables.enabled : undefined) ?? state.enabled;
  return (
    <View>
      <Group>
        <SwitchRow
          label={t`Back up every day`}
          icon="backup"
          value={enabled}
          saving={isPending}
          onChange={(value) => mutate({ enabled: value })}
        />
      </Group>
      <Reveal open={enabled}>
        <WhenAndHowMany state={state} now={now} />
      </Reveal>
    </View>
  );
}
