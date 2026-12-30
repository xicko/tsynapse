import { t } from '@lingui/core/macro';
import type { AgentMessageInputBody, AgentSession } from '@tsynapse/api';
import { ArrowUp, Clock, ListEnd } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { shortcutLabel } from '@/keyboard/use-shortcut';

import { isInTurn } from '../live/in-turn';
import { isOffered, useSessionProvider } from '../use-providers';

export type When = NonNullable<AgentMessageInputBody['when']>;

export const whenTitle = t`When the agent gets the message`;

const onApple = shortcutLabel('k') === '⌘K';
const keysOf: Readonly<Record<When, Pick<MenuItem, 'ways'>>> = onApple
  ? { now: { ways: [['↵']] }, after_turn: { ways: [['⌥', '↵']] } }
  : { now: { ways: [['Enter']] }, after_turn: { ways: [['Alt', 'Enter']] } };

export function useCanWait(session: AgentSession, computer: string) {
  const provider = useSessionProvider(session);
  const isOutdated = provider !== undefined && !isOffered(provider, 'queue');
  return {
    inTurn: isInTurn(session),
    blocked: isOutdated ? t`Update tsynapse on ${computer} to queue messages.` : undefined,
  };
}

type WaysOptions = {
  readonly canWait: ReturnType<typeof useCanWait>;
  readonly blocked: string | undefined;
  readonly hasKeys: boolean;
  readonly onSend: (when: When) => void;
  readonly onLater: () => void;
};

export function waysToSend(options: WaysOptions): readonly MenuItem[] {
  const { canWait, blocked, hasKeys, onSend, onLater } = options;
  const part = whenTitle;
  const wayOf = (when: When, label: string, icon: typeof Clock): MenuItem => ({
    name: when,
    label,
    icon,
    part,
    blocked,
    ...(hasKeys ? keysOf[when] : {}),
    run: () => onSend(when),
  });
  const afterTurn = wayOf('after_turn', t`After this turn`, ListEnd);
  return [
    wayOf('now', t`Now`, ArrowUp),
    ...(canWait.inTurn ? [{ ...afterTurn, blocked: canWait.blocked ?? blocked }] : []),
    { name: 'later', label: t`Later…`, icon: Clock, part, run: onLater },
  ];
}
