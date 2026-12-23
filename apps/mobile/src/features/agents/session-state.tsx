import type { AgentSession } from '@tsynapse/api';
import { Text, View, XStack } from 'tamagui';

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

const interrupted = { label: 'Interrupted, goes on by itself', color: '$warningText' } as const;

type SessionStateProps = {
  readonly session: AgentSession;
  readonly standstill: string | undefined;
};

function stateOf({ session, standstill }: SessionStateProps) {
  if (standstill) return { label: standstill, color: '$textMuted' } as const;
  if (session.continues === 'restart') return interrupted;
  return session.state === 'idle' && session.unanswered ? unanswered : states[session.state];
}

export function stateLabel(props: SessionStateProps): string {
  return stateOf(props).label;
}

export function SessionState(props: SessionStateProps) {
  const { label, color } = stateOf(props);
  return (
    <XStack items="center" gap="$2" shrink={1} minW={0}>
      <View width={8} height={8} rounded="$round" bg={color} />
      <Text shrink={1} fontSize="$2" fontWeight="500" color={color} numberOfLines={2}>
        {label}
      </Text>
    </XStack>
  );
}
