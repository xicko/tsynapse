import { Save } from '@tamagui/lucide-icons';
import { BottomSheet, Button, ChoiceGroup, Group, Problem, Reveal, SwitchRow } from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import type { BackupState } from '@tsynapse/api';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { Text, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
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

function Schedule({ state, now }: { readonly state: BackupState; readonly now: number }) {
  const { mutate, isPending, variables } = useChangeBackups();
  const { hour, kept, timeZone } = { ...state, ...(isPending ? variables : {}) };
  const isHere = isInThisZone({ timeZone }, now);
  return (
    <YStack gap="$4" pt="$4">
      <TimeField
        wholeHours
        changes="when left"
        label="Time"
        hint={isHere ? undefined : `Now at ${hourName(hour)} in ${timeZone}`}
        value={isHere ? hourName(hour) : undefined}
        onChange={(time) => {
          if (time) mutate({ hour: hourOf(time), timeZone: deviceTimeZone() });
        }}
      />
      <ChoiceGroup
        label="Backups to keep"
        hint="Older ones also go when the disk gets full. The last two good ones always stay."
        choices={withCurrent(numbers, kept).map((value) => ({ value, label: String(value) }))}
        selected={kept}
        onSelect={(chosen) => mutate({ kept: chosen })}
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
    <SheetScroll>
      <YStack>
        <Group>
          <SwitchRow
            label="Back up every day"
            hint="Saves the database and the files on the disk of the hub, and checks what was saved"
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
        <Button icon={Save} busy={busy} onPress={() => make.mutate()}>
          Back up now
        </Button>
        {problem ? <Problem lasts>{problem}</Problem> : null}
        <Text fontSize="$2" color="$textMuted" aria-live="polite">
          {`Last backup: ${detail}`}
        </Text>
      </YStack>
      <CopyKeepers state={state} now={now} />
    </SheetScroll>
  );
}

export function BackupSheet() {
  return (
    <BottomSheet id="backup-sheet" title="Backups">
      <QueryView
        query={useBackups()}
        loading="Reading the backups…"
        failed="Could not load the backups"
        fits="content"
      >
        {(state) => <Choices state={state} />}
      </QueryView>
    </BottomSheet>
  );
}
