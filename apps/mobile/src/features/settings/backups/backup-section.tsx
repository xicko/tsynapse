import { t } from '@lingui/core/macro';
import { Group, InfoRow, Row, Section } from '@tsynapse/ui';

import { explains } from '@/explained/explained-sheet';
import { SavedDataNotes } from '@/queries/query-view';
import { useProblem } from '@/queries/use-problem';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { choicesOf, lastBackup, lastCopy } from './backup-facts';
import { useBackups } from './backup-queries';
import { CopiesQuestion } from './copies-question';

export function BackupSection() {
  const backups = useBackups();
  const state = backups.data;
  const now = useNow();
  const problem = useProblem(backups.error);
  const unknown = { detail: problem ? t`No data` : t`Reading…` };
  return (
    <Section label={t`Backups`} onInfo={explains('backups')}>
      <SavedDataNotes query={backups} inGap="$2" />
      <Group>
        <InfoRow
          isLive
          title={t`Last backup`}
          icon="backup"
          {...(state ? lastBackup(state, now) : unknown)}
        />
        <InfoRow
          isLive
          title={t`Last copy elsewhere`}
          icon="copyElsewhere"
          {...(state ? lastCopy(state, now) : unknown)}
        />
        {state && !state.copies.asked && state.copies.keepers.length === 0 ? (
          <CopiesQuestion />
        ) : null}
        <Row
          title={t`Backup choices`}
          icon="choices"
          detail={state && choicesOf(state, now)}
          disabled={!state}
          onPress={() => void openSheet('backup-sheet')}
        />
      </Group>
    </Section>
  );
}
