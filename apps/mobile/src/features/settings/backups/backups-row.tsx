import { t } from '@lingui/core/macro';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { shortFact } from './backup-facts';
import { useBackups } from './backup-queries';
import { backupsHref } from './backups-href';
import { CopiesQuestion } from './copies-question';

export function BackupsRow() {
  const query = useBackups();
  useTellMissing(query, t`the backups`);
  const { data: state, isLoading } = query;
  const now = useNow();
  const unknown = { detail: isLoading ? t`Reading…` : t`No data` };
  return (
    <>
      <Row
        title={t`Backups`}
        icon="backup"
        {...(state ? shortFact(state, now) : unknown)}
        onPress={() => router.push(backupsHref)}
      />
      {state && !state.copies.asked && state.copies.keepers.length === 0 ? (
        <CopiesQuestion />
      ) : null}
    </>
  );
}
