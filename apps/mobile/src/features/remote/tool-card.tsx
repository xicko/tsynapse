import type { Unlock } from '@tamagui/lucide-icons';
import { Card, scale, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

type ToolCardProps = {
  readonly title: string;
  readonly icon: typeof Unlock;
  readonly description?: string;
  readonly children: ReactNode;
};

export function ToolCard({ title, icon: Icon, description, children }: ToolCardProps) {
  return (
    <Card>
      <YStack gap="$3">
        <XStack items="center" gap="$2">
          <Icon size={scale.icon.large} />
          <Text role="heading" fontSize="$5" fontWeight="600">
            {title}
          </Text>
        </XStack>
        {description ? (
          <Text fontSize="$2" color="$textMuted">
            {description}
          </Text>
        ) : null}
        {children}
      </YStack>
    </Card>
  );
}
