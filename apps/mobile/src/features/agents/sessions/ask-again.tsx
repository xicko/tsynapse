import type { AgentSession } from '@tsynapse/api';
import { RotateCcw } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { Notice } from '../notice';
import { revealHidden } from '../text/plain-text';

import { Failure } from './failure';
import { useAskAgain } from './session-queries';

type AskAgainProps = {
  readonly session: AgentSession;
  readonly onAsked?: () => void;
};

export function stoppedUnanswered({ state, unanswered }: AgentSession): string | undefined {
  return state === 'idle' ? unanswered : undefined;
}

export function AskAgain({ session, onAsked }: AskAgainProps) {
  const { mutate, isPending, error } = useAskAgain(session.id, onAsked);
  const tool = stoppedUnanswered(session);
  if (!tool) return null;
  return (
    <>
      <Notice
        title="Stopped, because nobody answered"
        message={`It asked to use ${revealHidden(tool)} and did nothing else after that.`}
      />
      <Failure what="Asking again" error={error} />
      <Button
        self="flex-start"
        icon={RotateCcw}
        busy={isPending}
        disabled={isPending}
        onPress={() => mutate(tool)}
      >
        Let it ask again
      </Button>
    </>
  );
}
