import type { AgentSession } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';

import { openPublish } from './publish-sheet';

type PublishButtonProps = { readonly session: AgentSession; readonly computer: string };

function mayPublish({ approvalPolicy, runningPolicy, worktree }: AgentSession): boolean {
  return (runningPolicy ?? approvalPolicy) !== 'read_only' && !worktree?.removed;
}

export function PublishButton({ session, computer }: PublishButtonProps) {
  if (!mayPublish(session)) return null;
  return (
    <Button
      look="outline"
      aria-haspopup="dialog"
      onPress={() => openPublish({ session, computer })}
    >
      Open a pull request…
    </Button>
  );
}
