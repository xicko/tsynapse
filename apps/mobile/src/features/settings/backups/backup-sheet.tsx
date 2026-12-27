import { Save } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  Button,
  ChoiceGroup,
  confirm,
  Group,
  LoadingState,
  oneOff,
  Problem,
  Reveal,
  SwitchRow,
} from '@tsynapse/ui';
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

const asTheAnswer = oneOff(200, 'about as high as the answer, so that nothing jumps');
const hours = [0, 1, 2, 3, 4, 5, 6, 12, 18, 22] as const;
const numbers = [3, 7, 14, 30] as const;

async function agreesToFewer(chosen: number, stored: number): Promise<boolean> {
  const over = stored - chosen;
  if (over <= 0) return true;
  return confirm({
    title: `Keep only ${chosen} backups?`,
    message: `${over === 1 ? 'The oldest one goes' : `The ${over} oldest ones go`} at the next backup and cannot come back.`,
    confirmLabel: over === 1 ? 'Delete 1' : `Delete ${over}`,
    destroys: true,
  });
}

function Schedule({ state, now }: { readonly state: BackupState; readonly now: number }) {
  const { mutate, isPending, variables } = useChangeBackups();
  const { hour, kept, timeZone } = { ...state, ...(isPending ? variables : {}) };
  const isHere = isInThisZone({ timeZone }, now);
  const keep = async (chosen: number) => {
    if (await agreesToFewer(chosen, state.stored ?? 0)) mutate({ kept: chosen });
  };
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
        hint="The last two good ones always stay."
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
    <SheetScroll>
      <YStack>
        <Group>
          <SwitchRow
            label="Back up every day"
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

function Content() {
  const { data: state, error, refetch } = useBackups();
  const problem = useProblem(error);
  if (state) return <Choices state={state} />;
  return (
    <YStack height={asTheAnswer}>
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
