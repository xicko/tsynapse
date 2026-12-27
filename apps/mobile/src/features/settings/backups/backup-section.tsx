import { ArchiveRestore } from '@tamagui/lucide-icons';
import { Group, Problem, Row, Section, StaleNotice } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SheetManager } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { explains } from '@/explained/explained-sheet';
import { useProblem } from '@/queries/use-problem';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { choicesOf, lastBackup, lastCopy, type Fact } from './backup-facts';
import { useBackups } from './backup-queries';
import { CopiesQuestion } from './copies-question';

type FactLineProps = { readonly title: string; readonly fact: Fact };

function FactLine({ title, fact }: FactLineProps) {
  return (
    <LinedRow role="group" aria-label={title} flexDirection="column" items="stretch" gap="$0.5">
      <Text fontSize="$3" fontWeight="500">
        {title}
      </Text>
      {fact.problem ? <Problem lasts>{fact.problem}</Problem> : null}
      <Text fontSize="$2" color="$textMuted" aria-live="polite">
        {fact.detail}
      </Text>
    </LinedRow>
  );
}

export function BackupSection() {
  const backups = useBackups();
  const state = backups.data;
  const now = useNow();
  const problem = useProblem(backups.error);
  const unknown = { detail: problem ? 'No data' : 'Reading…' };
  return (
    <Section label="Backups" onInfo={explains('backups')}>
      {problem ? <StaleNotice message={problem} onRetry={() => void refetch()} /> : null}
      <Group>
        <FactLine title="Last backup" fact={state ? lastBackup(state, now) : unknown} />
        <FactLine title="Last copy elsewhere" fact={state ? lastCopy(state, now) : unknown} />
        {state && !state.copies.asked && state.copies.keepers.length === 0 ? (
          <CopiesQuestion />
        ) : null}
        <Row
          title="Backup choices"
          icon={ArchiveRestore}
          detail={state && choicesOf(state, now)}
          disabled={!state}
          onPress={() => void openSheet('backup-sheet')}
        />
      </Group>
    </Section>
  );
}
