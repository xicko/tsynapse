import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import {
  Button,
  endGoesBelow,
  FadeIn,
  oneLineOrTwo,
  PlatformIcon,
  scale,
  SmoothHeight,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

export type AnsweringNode = Pick<Node, 'id' | 'displayName' | 'os'>;

type ComputerFrameProps = {
  readonly node: AnsweringNode;
  readonly stage: 'asked' | 'answered' | 'failed';
  readonly isWaiting: boolean;
  readonly status: string | undefined;
  readonly note: string | undefined;
  readonly gap?: '$2' | '$4';
  readonly onAskAgain: (() => void) | undefined;
  readonly children: ReactNode;
};

export function ComputerFrame(props: ComputerFrameProps) {
  const { node, stage, isWaiting, status, note, gap = '$2', onAskAgain, children } = props;
  return (
    <YStack gap="$2" role="group" aria-label={node.displayName}>
      <XStack items="center" gap="$2" px="$1" minH="$6">
        <PlatformIcon platform={node.os} size={scale.icon.standard} />
        <XStack {...endGoesBelow} flex={1} minW={0} items="center" columnGap="$2">
          <Text
            {...textBeforeAnEnd()}
            role="heading"
            fontWeight="600"
            numberOfLines={oneLineOrTwo()}
          >
            {node.displayName}
          </Text>
          {isWaiting ? <Waiting /> : null}
          <Text aria-live="polite" fontSize="$2" color="$textMuted">
            {status}
          </Text>
        </XStack>
      </XStack>
      <SmoothHeight>
        <FadeIn key={stage}>
          <YStack gap={gap}>
            {children}
            {note ? (
              <Text px="$1" fontSize="$2" color="$textMuted">
                {note}
              </Text>
            ) : null}
            {onAskAgain ? (
              <Button
                look="outline"
                self="flex-start"
                aria-label={t`Ask ${{ displayName: node.displayName }} again`}
                onPress={onAskAgain}
              >{t`Ask again`}</Button>
            ) : null}
          </YStack>
        </FadeIn>
      </SmoothHeight>
    </YStack>
  );
}
