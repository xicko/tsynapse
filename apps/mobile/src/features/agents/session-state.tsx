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

export function stateLabel(state: AgentSession['state']): string {
  return states[state].label;
}

export function SessionState({ state }: { readonly state: AgentSession['state'] }) {
  const { label, color } = states[state];
  return (
    <XStack items="center" gap="$2">
      <View width={8} height={8} rounded="$round" bg={color} />
      <Text fontSize="$2" fontWeight="500" color={color}>
        {label}
      </Text>
    </XStack>
  );
}
