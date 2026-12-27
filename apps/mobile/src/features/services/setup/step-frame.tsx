import { t } from '@lingui/core/macro';
import { CheckCircle2, Circle } from '@tamagui/lucide-icons';
import { Card, type OnInfo, Reveal, Text, WithInfo } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

type StepFrameProps = {
  readonly title: string;
  readonly done: boolean;
  readonly onInfo?: OnInfo;
  readonly children: ReactNode;
};

export function StepFrame({ title, done, onInfo, children }: StepFrameProps) {
  return (
    <Card gap="$0">
      <XStack
        gap="$3"
        items="center"
        role="group"
        aria-label={done ? t`${title}: done` : t`${title}: to do`}
      >
        {done ? <CheckCircle2 color="$successText" /> : <Circle color="$textMuted" />}
        <View flex={1}>
          <WithInfo label={title} onInfo={onInfo}>
            <Text fontWeight="600">{title}</Text>
          </WithInfo>
        </View>
      </XStack>
      <Reveal open={!done}>
        <YStack gap="$3" pt="$3">
          {children}
        </YStack>
      </Reveal>
    </Card>
  );
}
