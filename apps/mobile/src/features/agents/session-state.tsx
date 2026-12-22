import type { AgentSession } from '@tsynapse/api';
import { Text, View, XStack } from 'tamagui';

const states = {
  starting: { label: 'Starting', color: '$blue9' },
  working: { label: 'Working', color: '$blue9' },
  waiting: { label: 'Waits for your answer', color: '$orange9' },
  idle: { label: 'Your turn', color: '$green10' },
  stopped: { label: 'Stopped', color: '$color9' },
  failed: { label: 'Failed', color: '$red10' },
} as const satisfies Record<
  AgentSession['state'],
  { readonly label: string; readonly color: `$${string}` }
>;

export function stateLabel(state: AgentSession['state']): string {
  return states[state].label;
}

export function SessionState({ state }: { readonly state: AgentSession['state'] }) {
  const { label, color } = states[state];
  return (
    <XStack items="center" gap="$2">
      <View width={8} height={8} rounded={4} bg={color} />
      <Text fontSize="$2" fontWeight="500" color={color}>
        {label}
      </Text>
    </XStack>
  );
}
