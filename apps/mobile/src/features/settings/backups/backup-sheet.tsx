import { Save } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  Button,
  ChoiceGroup,
  ErrorState,
  Group,
  LoadingState,
  Reveal,
  SwitchRow,
} from '@tsynapse/ui';
import type { BackupState } from '@tsynapse/api';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { useProblem } from '@/queries/use-problem';
import { deviceTimeZone } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { hourName, isInThisZone, lastBackup, withCurrent } from './backup-facts';
import { useBackups, useChangeBackups, useMakeBackup } from './backup-queries';
import { CopyKeepers } from './copy-keepers';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'backup-sheet': SheetDefinition;
  }
}

const hours = [0, 1, 2, 3, 4, 5, 6, 12, 18, 22] as const;
const numbers = [3, 7, 14, 30] as const;
const elsewhere = -1;

function Schedule({ state, now }: { readonly state: BackupState; readonly now: number }) {
  const { mutate, isPending, variables } = useChangeBackups();
  const { hour, kept, timeZone } = { ...state, ...(isPending ? variables : {}) };
  const isHere = isInThisZone({ timeZone }, now);
  return (
    <YStack gap="$4" pt="$4">
      <ChoiceGroup
        label="Time"
        hint={isHere ? undefined : `Now at ${hourName(hour)} in ${timeZone}`}
        choices={withCurrent(hours, isHere ? hour : 0).map((value) => ({
          value,
          label: hourName(value),
        }))}
        selected={isHere ? hour : elsewhere}
        onSelect={(chosen) => mutate({ hour: chosen, timeZone: deviceTimeZone() })}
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
            label="Back up every night"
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
        <Button icon={Save} disabled={busy} onPress={() => make.mutate()}>
          {busy ? 'Backing up…' : 'Back up now'}
        </Button>
        {problem ? (
          <Text fontSize="$2" color="$dangerText">
            {problem}
          </Text>
        ) : null}
        <Text fontSize="$2" color="$textMuted" aria-live="polite">
          {`Last backup: ${detail}`}
        </Text>
      </YStack>
      <CopyKeepers state={state} now={now} />
    </SheetScroll>
  );
}

function Content() {
  const { data: state, error, refetch } = useBackups();
  const problem = useProblem(error);
  if (state) return <Choices state={state} />;
  return (
    <YStack height={200}>
      {problem ? (
        <ErrorState title="No answer" message={problem} onRetry={() => void refetch()} />
      ) : (
        <LoadingState message="Reading the backups…" />
      )}
    </YStack>
  );
}

export function BackupSheet() {
  return (
    <BottomSheet id="backup-sheet" title="Backups">
      <Content />
    </BottomSheet>
  );
}
