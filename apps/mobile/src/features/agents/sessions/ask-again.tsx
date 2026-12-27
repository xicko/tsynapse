import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { RotateCcw } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { Failure } from '@/components/failure';
import { Notice } from '@/components/notice';
import { revealHidden } from '@/components/plain-text';

import { useAskAgain } from './session-queries';

type AskAgainProps = {
  readonly session: AgentSession;
  readonly onAsked?: () => void;
};

export function stoppedUnanswered({ state, unanswered }: AgentSession): string | undefined {
  return state === 'idle' ? unanswered : undefined;
}

function whatHappened(tool: string): string {
  if (tool === 'question') return t`It asked you a question and did nothing else after that.`;
  if (tool === 'plan') return t`It showed you a plan and changed nothing.`;
  return t`It asked to use ${{ tool: revealHidden(tool) }} and did nothing else after that.`;
}

export function AskAgain({ session, onAsked }: AskAgainProps) {
  const { mutate, isPending, error } = useAskAgain(session, onAsked);
  const tool = stoppedUnanswered(session);
  if (!tool) return null;
  return (
    <>
      <Notice title={t`Stopped, because nobody answered`} message={whatHappened(tool)} />
      <Failure what={t`Asking again`} error={error} />
      <Button
        self="flex-start"
        icon={RotateCcw}
        busy={isPending}
        disabled={isPending}
        onPress={() => mutate(tool)}
      >
        {t`Let it ask again`}
      </Button>
    </>
  );
}
