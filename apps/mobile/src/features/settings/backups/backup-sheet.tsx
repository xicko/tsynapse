import { plural, t } from '@lingui/core/macro';
import {
  BottomSheet,
  Button,
  ChoiceGroup,
  confirm,
  Group,
  pictures,
  Problem,
  Reveal,
  SwitchRow,
  Text,
} from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import type { BackupState } from '@tsynapse/api';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { QueryView } from '@/queries/query-view';
import { deviceTimeZone } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { hourName, hourOf, isInThisZone, lastBackup, withCurrent } from './backup-facts';
import { useBackups, useChangeBackups, useMakeBackup } from './backup-queries';
import { CopyKeepers } from './copy-keepers';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'backup-sheet': SheetDefinition;
  }
}

const numbers = [3, 7, 14, 30] as const;

async function agreesToFewer(chosen: number, stored: number): Promise<boolean> {
  const over = stored - chosen;
  if (over <= 0) return true;
  return confirm({
    title: plural(chosen, { one: 'Keep only # backup?', other: 'Keep only # backups?' }),
    message: plural(over, {
      one: 'The oldest one goes at the next backup and cannot come back.',
      other: 'The # oldest ones go at the next backup and cannot come back.',
    }),
    confirmLabel: t`Delete ${over}`,
    icon: 'delete',
    because: 'lost',
  });
}

function Schedule({ state, now }: { readonly state: BackupState; readonly now: number }) {
  const { mutate, isPending, variables } = useChangeBackups();
  const { hour, kept, timeZone } = { ...state, ...(isPending ? variables : {}) };
  const isHere = isInThisZone({ timeZone }, now);
  const at = hourName(hour);
  const keep = async (chosen: number) => {
    if (await agreesToFewer(chosen, state.stored ?? 0)) mutate({ kept: chosen });
  };
  return (
    <YStack gap="$4" pt="$4">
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

function Choices({ state }: { readonly state: BackupState }) {
  const now = useNow();
  const change = useChangeBackups();
  const make = useMakeBackup();
  const enabled = (change.isPending ? change.variables.enabled : undefined) ?? state.enabled;
  const { detail, problem } = lastBackup(state, now);
  const busy = state.running || make.isPending;
  return (
    <>
      <YStack>
        <Group>
          <SwitchRow
            label={t`Back up every day`}
            icon="backup"
            value={enabled}
            saving={change.isPending}
            onChange={(value) => change.mutate({ enabled: value })}
          />
        </Group>
        <Reveal open={enabled}>
          <Schedule state={state} now={now} />
        </Reveal>
      </YStack>
      <YStack gap="$2">
        <Button icon={pictures.backup} busy={busy} onPress={() => make.mutate()}>
          {t`Back up now`}
        </Button>
        {problem ? <Problem lasts>{problem}</Problem> : null}
        <Text fontSize="$2" color="$textMuted" aria-live="polite">
          {t`Last backup: ${detail}`}
        </Text>
      </YStack>
      <CopyKeepers state={state} now={now} />
    </>
  );
}

export function BackupSheet() {
  return (
    <BottomSheet id="backup-sheet" title={t`Backups`}>
      <QueryView
        query={useBackups()}
        loading={t`Reading the backups…`}
        failed={t`Could not load the backups`}
        fits="content"
      >
        {(state) => <Choices state={state} />}
      </QueryView>
    </BottomSheet>
  );
}
