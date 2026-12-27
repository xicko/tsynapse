import { t } from '@lingui/core/macro';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useTellProblems } from '@/features/problems/problems-queries';
import { useProblemNotice } from '@/navigation/use-notices';

export function HubRow() {
  useTellProblems();
  const notice = useProblemNotice();
  return (
    <Row
      title={t`Hub`}
      detail={notice ? undefined : t`Address and backups`}
      icon="hub"
      problem={notice?.text}
      onPress={() => router.push('/hub')}
    />
  );
}
