import { t } from '@lingui/core/macro';
import { IconButton } from '@tsynapse/ui';
import { ApiError, type AgentSession } from '@tsynapse/api';
import { RotateCcw, Square } from '@tamagui/lucide-icons';
import { router } from 'expo-router';

import { startHref } from '../agent-routes';
import { isInTurn } from '../live/in-turn';
import { hasEnded } from '../overview/arrange-sessions';

import { useInterruptTurn } from './session-queries';
import type { EndingAgent } from './use-ending-agent';

const olderNode = 'urn:tsynapse:agents:older-node';

function canOnlyEnd(error: unknown): boolean {
  if (!(error instanceof ApiError)) return false;
  return error.problem?.type === olderNode || error.status === 404 || error.status === 405;
}

export function useStoppedTurn(session: AgentSession, ending: EndingAgent) {
  const interrupt = useInterruptTurn(session.id);
  const { lastSequence } = session;
  const isInside = isInTurn(session);
  const wasTold = interrupt.isSuccess && interrupt.variables === lastSequence;
  return {
    error: isInside && !canOnlyEnd(interrupt.error) ? interrupt.error : undefined,
    isInside,
    isStopping: interrupt.isPending || (isInside && wasTold),
    stop: () =>
      interrupt.mutate(lastSequence, {
        onError: (error) => {
          if (canOnlyEnd(error)) void ending.askAndEnd('older');
        },
      }),
  };
}

type StopButtonProps = {
  readonly session: AgentSession;
  readonly turn: ReturnType<typeof useStoppedTurn>;
  readonly ending: EndingAgent;
};

export function StopButton({ session, turn, ending }: StopButtonProps) {
  if (hasEnded(session)) {
    if (session.question) return null;
    return (
      <IconButton
        label={t`Start again with the same settings`}
        icon={RotateCcw}

        onPress={() => router.push(startHref(session.id))}
        look="secondary"
      />
    );
  }
  if (session.continues !== undefined) {
    return (
      <IconButton
        label={t`Do not wait`}
        icon={Square}
        busy={ending.isPending}
        onPress={() => void ending.askAndEnd('waits')}
        look="secondary"
      />
    );
  }
  return (
    <IconButton
      label={t`Stop this turn`}
      icon={Square}
      busy={turn.isStopping || ending.isPending}
      disabled={!turn.isInside}
      onPress={turn.stop}
      look="secondary"
    />
  );
}
