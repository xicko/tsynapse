import { Text, XStack } from 'tamagui';

export type ProjectUsageNumbers = {
  readonly processor?: string | undefined;
  readonly memory?: string | undefined;
  readonly limit?: string | undefined;
};

export function ProjectUsage({ processor, memory, limit }: ProjectUsageNumbers) {
  const parts = [processor, memory, limit].filter(Boolean);
  if (parts.length === 0) return null;
  return (
    <XStack>
      <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
        {parts.join(' · ')}
      </Text>
    </XStack>
  );
}
