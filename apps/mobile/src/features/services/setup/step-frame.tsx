import { CheckCircle2, Circle } from '@tamagui/lucide-icons';
import { Card, Reveal } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

type StepFrameProps = {
  readonly title: string;
  readonly done: boolean;
  readonly children: ReactNode;
};

export function StepFrame({ title, done, children }: StepFrameProps) {
  return (
    <Card gap="$0">
      <XStack
        gap="$3"
        items="center"
        role="group"
        aria-label={`${title}: ${done ? 'done' : 'to do'}`}
      >
        {done ? <CheckCircle2 color="$successText" /> : <Circle color="$textMuted" />}
        <Text flex={1} fontWeight="600">
          {title}
        </Text>
      </XStack>
      <Reveal open={!done}>
        <YStack gap="$3" pt="$3">
          {children}
        </YStack>
      </Reveal>
    </Card>
  );
}
