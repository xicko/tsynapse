import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { lettersInHeader } from '@/theme/app-theme';
import { comingTime } from '@/time/format-time';

import { nextRound } from './loops/loop-words';

const states = {
  starting: { label: t`Starting`, color: '$infoText' },
  working: { label: t`Working`, color: '$infoText' },
  waiting: { label: t`Waits for your answer`, color: '$warningText' },
  idle: { label: t`Your turn`, color: '$successText' },
  stopped: { label: t`Stopped`, color: '$textMuted' },
  failed: { label: t`Failed`, color: '$dangerText' },
} as const satisfies Record<
  AgentSession['state'],
  { readonly label: string; readonly color: `$${string}` }
>;

const unanswered = { label: t`Stopped, nobody answered`, color: '$warningText' } as const;

const overloaded = { label: t`Model overloaded`, color: '$warningText' } as const;

const usedUp = { label: t`Stopped, its allowance is used up`, color: '$warningText' } as const;

const rests = { label: t`Idle`, color: '$textMuted' } as const;

const interrupted = { label: t`Interrupted, continues by itself`, color: '$warningText' } as const;

const handedOver = { label: t`Usage limit, handed over`, color: '$warningText' } as const;

export type ShownState = Pick<StateLineProps, 'label' | 'color'>;

type SessionStateProps = {
  readonly session: AgentSession;
  readonly standstill: string | undefined;
  readonly now: number;
  readonly inHeader?: boolean;
};

function limitLabel(resetsAt: string | undefined, now: number): string {
  return !resetsAt || Date.parse(resetsAt) <= now
    ? t`Usage limit reset, continues soon`
    : t`Usage limit, continues at ${{ comingTime: comingTime(resetsAt, now) }}`;
}

function idleState({ background = 0, role, loops = [] }: AgentSession, now: number) {
  const idle = role === 'worker' ? rests : states.idle;
  const goingOn =
    background > 0 && plural(background, { one: '# task runs on', other: '# tasks run on' });
  const label = [nextRound(loops, now) ?? idle.label, goingOn].filter(Boolean).join(', ');
  return { ...idle, label };
}

export function stateOf({
  session,
  standstill,
  now,
}: Omit<SessionStateProps, 'inHeader'>): ShownState {
  if (standstill) return { label: standstill, color: '$textMuted' } as const;
  if (session.overload) return overloaded;
  if (session.continues === 'restart') return interrupted;
  if (session.continues === 'limit' && session.handOver?.waits) return handedOver;
  if (session.continues === 'limit') {
    return { label: limitLabel(session.continuesAt, now), color: '$warningText' } as const;
  }
  if (session.state === 'stopped' && session.allowance?.usedUp) return usedUp;
  if (session.state !== 'idle') return states[session.state];
  return session.unanswered ? unanswered : idleState(session, now);
}

export function stateLabel(props: Omit<SessionStateProps, 'inHeader'>): string {
  return stateOf(props).label;
}

type StateLineProps = {
  readonly label: string;
  readonly color: '$infoText' | '$warningText' | '$successText' | '$dangerText' | '$textMuted';
  readonly inHeader?: boolean;
  readonly plain?: boolean;
  readonly quiet?: boolean;
};

const saidInLists = ['$infoText', '$warningText', '$dangerText'];

export const isSaidInLists = ({ color }: ShownState): boolean => saidInLists.includes(color);

export function SessionState({
  inHeader = false,
  plain = false,
  quiet = false,
  ...props
}: SessionStateProps & { readonly plain?: boolean; readonly quiet?: boolean }) {
  return <StateLine {...stateOf(props)} inHeader={inHeader} plain={plain} quiet={quiet} />;
}

export function StateLine({
  label,
  color,
  inHeader = false,
  plain = false,
  quiet = false,
}: StateLineProps) {
  const isCalling = color === '$warningText' || color === '$dangerText';
  const words = quiet && !isCalling ? '$textMuted' : color;
  return (
    <XStack items="center" gap="$2" shrink={1} minW={0}>
      {plain ? null : <View width="$2" height="$2" rounded="$round" bg={color} />}
      <Text
        {...(inHeader ? lettersInHeader : {})}
        shrink={1}
        text="left"
        fontSize="$2"
        fontWeight="500"
        color={words}
        numberOfLines={inHeader ? 1 : 2}
      >
        {label}
      </Text>
    </XStack>
  );
}
