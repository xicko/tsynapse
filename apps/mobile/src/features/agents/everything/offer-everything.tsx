import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';

import { sentence } from '@/sentences/sentence';

import { hasEnded } from '../overview/arrange-sessions';
import { ownerKey } from '../owner-key/owner-key-queries';
import { useComputers } from '../use-computers';

import { openEverything } from './everything-sheet';

function mayHaveIt(session: AgentSession): boolean {
  const { approvalPolicy, planning = false, withoutChecks } = session;
  return !hasEnded(session) && approvalPolicy !== 'read_only' && !planning && !withoutChecks;
}

export function OfferEverything({ session }: { readonly session: AgentSession }) {
  const refusal = useComputers().get(session.nodeId)?.trust?.refusal;
  if (!ownerKey || !mayHaveIt(session)) return null;
  if (refusal) {
    return (
      <Text fontSize="$2" color="$textMuted">
        {sentence(refusal)}
      </Text>
    );
  }
  return <Button onPress={() => openEverything(session)}>{t`Allow everything…`}</Button>;
}
