import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';

import { Failure } from '@/components/failure';
import { Notice } from '@/components/notice';

import { useAskAgainFirst } from './everything-queries';

export function EverythingAllowed({ session }: { readonly session: AgentSession }) {
  const { mutate, isPending, error } = useAskAgainFirst(session);
  if (!session.withoutChecks) return null;
  return (
    <Notice
      title={t`Everything is allowed`}
      message={t`The agent runs every command and changes every file without asking you.`}
    >
      <Failure what={t`Ask me again`} error={error} />
      <Button height="$true" busy={isPending} onPress={() => mutate(undefined)}>
        {t`Ask me again`}
      </Button>
    </Notice>
  );
}
