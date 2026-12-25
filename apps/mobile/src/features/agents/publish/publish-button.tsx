import type { AgentSession, AgentSessionBranch } from '@tsynapse/api';
import { Button, SteadyCaption } from '@tsynapse/ui';

import { openPublish } from './publish-sheet';
import { steps, stepsFor } from './publish-text';

type PublishButtonProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly branch: AgentSessionBranch | undefined;
};

const captions = steps.map(({ short }) => short);

function mayPublish({ approvalPolicy, runningPolicy, worktree }: AgentSession): boolean {
  return (runningPolicy ?? approvalPolicy) !== 'read_only' && !worktree?.removed;
}

export function PublishButton({ session, computer, branch }: PublishButtonProps) {
  const offered = stepsFor(branch);
  const caption = offered[0]?.short;
  if (!caption || !mayPublish(session)) return null;
  return (
    <Button
      look="outline"
      aria-label={caption}
      aria-haspopup="dialog"
      onPress={() => openPublish({ session, computer, offered })}
    >
      <SteadyCaption shown={caption} others={captions} />
    </Button>
  );
}
