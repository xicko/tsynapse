import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';

import { hasEnded } from '../overview/arrange-sessions';
import { ownerKey } from '../owner-key/owner-key-queries';

import { openEverything } from './everything-sheet';

function mayHaveIt(session: AgentSession): boolean {
  const { approvalPolicy, planning = false, withoutChecks } = session;
  return !hasEnded(session) && approvalPolicy !== 'read_only' && !planning && !withoutChecks;
}

export function OfferEverything({ session }: { readonly session: AgentSession }) {
  if (!ownerKey || !mayHaveIt(session)) return null;
  return <Button onPress={() => openEverything(session)}>{t`Allow everything…`}</Button>;
}
