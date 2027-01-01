import { t } from '@lingui/core/macro';
import { ApiError, type AgentSession } from '@tsynapse/api';
import { pictures, type MenuItem } from '@tsynapse/ui';
import { RotateCcw } from '@tamagui/lucide-icons';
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

export type TurnAction = {
  readonly name: 'stop' | 'leave' | 'restart';
  readonly label: string;
  readonly isBusy: boolean;
  readonly run: () => void;
};

type ActionOptions = {
  readonly session: AgentSession;
  readonly turn: ReturnType<typeof useStoppedTurn>;
  readonly ending: EndingAgent;
};

export function turnActionOf({ session, turn, ending }: ActionOptions): TurnAction | undefined {
  if (hasEnded(session)) {
    if (session.question) return undefined;
    return {
      name: 'restart',
      label: t`Start again with the same settings`,
      isBusy: false,
      run: () => router.push(startHref(session.id)),
    };
  }
  if (session.continues !== undefined) {
    return {
      name: 'leave',
      label: t`Do not wait`,
      isBusy: ending.isPending,
      run: () => void ending.askAndEnd('waits'),
    };
  }
  if (!turn.isInside && !ending.isPending) return undefined;
  return {
    name: 'stop',
    label: t`Stop this turn`,
    isBusy: turn.isStopping || ending.isPending,
    run: turn.stop,
  };
}

export function stopsWith(key: string, action: TurnAction | undefined): boolean {
  if (key !== 'Escape' || action?.name !== 'stop') return false;
  if (!action.isBusy) action.run();
  return true;
}

export function inMenu(action: TurnAction | undefined, hasKeys: boolean): readonly MenuItem[] {
  if (!action || action.isBusy) return [];
  const { name, label, run } = action;
  return [
    {
      name,
      label,
      icon: name === 'restart' ? RotateCcw : pictures.stop,
      ...(hasKeys && name === 'stop' ? { ways: [['Esc']] } : {}),
      run,
    },
  ];
}
