import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Group, Row } from '@tsynapse/ui';

import { isForAgents } from '@/features/nodes/capabilities';
import { useTellMissing } from '@/queries/missing-parts';

import { whoIsOlder } from '../changes/change-queries';
import { ownerKey } from '../owner-key/owner-key-queries';

import { openStepGuard } from './step-guard-sheet';
import { useStepGuard } from './step-queries';

export function StepGuardRow({ node }: { readonly node: Node }) {
  const mayAsk = node.connected && node.os !== 'windows' && isForAgents(node);
  const { data, error, refetch, isLoading } = useStepGuard(node.id, undefined, mayAsk);
  useTellMissing(
    { data, error, refetch, isLoading, holdsPage: false },
    t`protection of dangerous steps`,
    mayAsk && !whoIsOlder(error),
  );
  if (!mayAsk || !data || (!data.isOn && !ownerKey)) return null;
  return (
    <Group>
      <Row
        title={t`Dangerous steps`}
        detail={data.isOn ? t`Need your fingerprint` : t`Need no fingerprint`}
        icon="appLock"
        onPress={() => openStepGuard(node.id)}
      />
    </Group>
  );
}
