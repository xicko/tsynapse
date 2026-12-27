import type { Unlock } from '@tamagui/lucide-icons';
import { Card, scale, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { H4, XStack, YStack } from 'tamagui';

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
          <H4 size="$5">{title}</H4>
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
