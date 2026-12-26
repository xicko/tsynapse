import type { AgentSession } from '@tsynapse/api';
import { RotateCcw } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { Failure } from '@/components/failure';
import { Notice } from '@/components/notice';

import { revealHidden } from '../text/plain-text';

import { useAskAgain } from './session-queries';

type AskAgainProps = {
  readonly session: AgentSession;
  readonly onAsked?: () => void;
};

export function stoppedUnanswered({ state, unanswered }: AgentSession): string | undefined {
  return state === 'idle' ? unanswered : undefined;
}

function whatHappened(tool: string): string {
  if (tool === 'question') return 'It asked you a question and did nothing else after that.';
  if (tool === 'plan') return 'It showed you a plan and changed nothing.';
  return `It asked to use ${revealHidden(tool)} and did nothing else after that.`;
}

export function AskAgain({ session, onAsked }: AskAgainProps) {
  const { mutate, isPending, error } = useAskAgain(session, onAsked);
  const tool = stoppedUnanswered(session);
  if (!tool) return null;
  return (
    <>
      <Notice title="Stopped, because nobody answered" message={whatHappened(tool)} />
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
