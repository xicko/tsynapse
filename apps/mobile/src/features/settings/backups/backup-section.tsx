import { ArchiveRestore } from '@tamagui/lucide-icons';
import { Group, Row, Section, StaleNotice } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { useProblem } from '@/queries/use-problem';
import { useNow } from '@/time/use-now';

import { choicesOf, lastBackup, lastCopy, type Fact } from './backup-facts';
import { useBackups } from './backup-queries';
import { CopiesQuestion } from './copies-question';

type FactLineProps = { readonly title: string; readonly fact: Fact };

function FactLine({ title, fact }: FactLineProps) {
  return (
    <YStack
      role="group"
      aria-label={title}
      gap="$0.5"
      px="$4"
      py="$2.5"
      borderTopWidth={1}
      borderColor="$borderColor"
    >
      <Text fontSize="$3" fontWeight="500">
        {title}
      </Text>
      {fact.problem ? (
        <Text fontSize="$2" color="$dangerText">
          {fact.problem}
        </Text>
      ) : null}
      <Text fontSize="$2" color="$textMuted" aria-live="polite">
        {fact.detail}
      </Text>
    </YStack>
  );
}

export function BackupSection() {
  const { data: state, error, refetch } = useBackups();
  const now = useNow();
  const problem = useProblem(error);
  const unknown = { detail: problem ? 'No data' : 'Reading…' };
  return (
    <Section label="Backups">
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
          onPress={() => void SheetManager.show('backup-sheet')}
        />
      </Group>
    </Section>
  );
}
