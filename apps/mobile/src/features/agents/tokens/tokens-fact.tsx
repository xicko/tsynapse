import type { AgentTokens } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { Fact } from '@/components/facts';

import { exactly, usedOf } from './token-words';

const parts = [
  { key: 'input', name: 'New input' },
  { key: 'cacheWrite', name: 'Written to the cache' },
  { key: 'output', name: 'Output' },
  { key: 'cacheRead', name: 'Read from the cache' },
] as const satisfies readonly { key: keyof AgentTokens; name: string }[];

const small = { fontSize: '$2', color: '$textMuted' } as const;

export function TokensFact({ tokens }: { readonly tokens: AgentTokens | undefined }) {
  if (!tokens) return null;
  return (
    <YStack gap="$1">
      <Fact label="Tokens" icon="tokens">{`${exactly(usedOf(tokens))} used so far`}</Fact>
      <YStack pl="$11" gap="$1" maxW="$width.narrow">
        {parts.map(({ key, name }) => (
          <XStack key={key} justify="space-between" gap="$3">
            <Text {...small} shrink={1}>
              {name}
            </Text>
            <Text {...small} fontVariant={['tabular-nums']}>
              {exactly(tokens[key])}
            </Text>
          </XStack>
        ))}
        <Text {...small}>With its helpers, without the cache.</Text>
      </YStack>
    </YStack>
  );
}
