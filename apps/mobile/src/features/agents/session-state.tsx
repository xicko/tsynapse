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

function stateOf({ state, unanswered: tool }: AgentSession) {
  return state === 'idle' && tool ? unanswered : states[state];
}

export function stateLabel(session: AgentSession): string {
  return stateOf(session).label;
}

export function SessionState({ session }: { readonly session: AgentSession }) {
  const { label, color } = stateOf(session);
  return (
    <XStack items="center" gap="$2">
      <View width={8} height={8} rounded="$round" bg={color} />
      <Text fontSize="$2" fontWeight="500" color={color}>
        {label}
      </Text>
    </XStack>
  );
}
