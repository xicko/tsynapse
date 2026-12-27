import { plural } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { comingTime } from '@/time/format-time';

const states = {
  starting: { label: 'Starting', color: '$infoText' },
  working: { label: 'Working', color: '$infoText' },
  waiting: { label: 'Waits for your answer', color: '$warningText' },
  idle: { label: 'Your turn', color: '$successText' },
  stopped: { label: 'Stopped', color: '$textMuted' },
  failed: { label: 'Failed', color: '$dangerText' },
} as const satisfies Record<
  AgentSession['state'],
  { readonly label: string; readonly color: `$${string}` }
>;

const unanswered = { label: 'Stopped, nobody answered', color: '$warningText' } as const;

const rests = { label: 'Rests', color: '$textMuted' } as const;

const interrupted = { label: 'Interrupted, goes on by itself', color: '$warningText' } as const;

const handedOver = { label: 'Usage limit, handed over', color: '$warningText' } as const;

type SessionStateProps = {
  readonly session: AgentSession;
  readonly standstill: string | undefined;
  readonly now: number;
};

function limitLabel(resetsAt: string | undefined, now: number): string {
  return !resetsAt || Date.parse(resetsAt) <= now
    ? 'Usage limit reset, goes on soon'
    : `Usage limit, goes on at ${comingTime(resetsAt, now)}`;
}

function idleState({ background = 0, role }: AgentSession) {
  const idle = role === 'worker' ? rests : states.idle;
  if (background === 0) return idle;
  const goingOn = plural(background, { one: '# task runs on', other: '# tasks run on' });
  return { ...idle, label: `${idle.label}, ${goingOn}` };
}

function stateOf({ session, standstill, now }: SessionStateProps) {
  if (standstill) return { label: standstill, color: '$textMuted' } as const;
  if (session.continues === 'restart') return interrupted;
  if (session.continues === 'limit' && session.handOver?.waits) return handedOver;
  if (session.continues === 'limit') {
    return { label: limitLabel(session.continuesAt, now), color: '$warningText' } as const;
  }
  if (session.state !== 'idle') return states[session.state];
  return session.unanswered ? unanswered : idleState(session);
}

export function stateLabel(props: SessionStateProps): string {
  return stateOf(props).label;
}

type StateLineProps = {
  readonly label: string;
  readonly color: '$infoText' | '$warningText' | '$successText' | '$dangerText' | '$textMuted';
};

export function SessionState(props: SessionStateProps) {
  return <StateLine {...stateOf(props)} />;
}

export function StateLine({ label, color }: StateLineProps) {
  return (
    <XStack items="center" gap="$2" shrink={1} minW={0}>
      <View width="$2" height="$2" rounded="$round" bg={color} />
      <Text shrink={1} text="left" fontSize="$2" fontWeight="500" color={color} numberOfLines={2}>
        {label}
      </Text>
    </XStack>
  );
}
