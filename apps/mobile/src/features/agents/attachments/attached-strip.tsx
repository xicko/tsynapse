import { t } from '@lingui/core/macro';
import { X } from '@tamagui/lucide-icons';
import {
  Button,
  endGoesBelow,
  faded,
  FadeIn,
  fullTarget,
  motion,
  Problem,
  ProgressBar,
  reachable,
  Reveal,
  scale,
  settleEasing,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { useRef } from 'react';
import { ScrollView, type ScrollViewInstance } from 'react-native';
import Animated, { LinearTransition, useReducedMotion } from 'react-native-reanimated';
import { View, XStack, YStack } from 'tamagui';

import { useHubAddress } from '@/hub/use-hub-address';

import { attachmentAddress } from './attachment';
import { AttachmentTile } from './attachment-tile';
import { addressOfCopy } from './on-device/copies';
import type { Shown } from './use-attachments';

const side = 80;
const gliding = LinearTransition.duration(motion.standard).easing(settleEasing);

type TileProps = { readonly item: Shown; readonly onRemove: () => void };

function RemoveButton({ name, onPress }: { readonly name: string; readonly onPress: () => void }) {
  return (
    <View
      role="button"
      {...reachable}
      {...fullTarget}
      aria-label={t`Remove ${name}`}
      position="absolute"
      t={0}
      r={0}
      width="$true"
      height="$true"
      p="$1"
      items="flex-end"
      cursor="pointer"
      group
      pressStyle={{ opacity: faded.pressed }}
      onPress={onPress}
    >
      <View width="$5" height="$5" rounded="$4" items="center" justify="center" bg="$raised">
        <X size="$icon.small" color="$color" />
      </View>
    </View>
  );
}

function AttachedTile({ item, onRemove }: TileProps) {
  const hubAddress = useHubAddress();
  const { key, id, name, progress } = item;
  const address = addressOfCopy(key) ?? (id && attachmentAddress(hubAddress, id));
  const percent = progress?.name === 'uploading' ? Math.round(progress.share * 100) : 0;
  return (
    <AttachmentTile
      attachment={item}
      address={address}
      side={side}
      bad={progress?.name === 'failed'}
    >
      {progress && progress.name !== 'failed' ? (
        <View position="absolute" l="$1.5" r="$1.5" b="$1.5" pointerEvents="none">
          <FadeIn>
            <YStack gap="$1">
              <View self="flex-end" px="$1" rounded="$2" bg="$raised" aria-hidden>
                <Text fontSize="$1" fontVariant={['tabular-nums']}>{`${percent}%`}</Text>
              </View>
              <ProgressBar label={t`Upload of ${name}`} percent={percent} />
            </YStack>
          </FadeIn>
        </View>
      ) : null}
      <RemoveButton name={name} onPress={onRemove} />
    </AttachmentTile>
  );
}

type FailureLineProps = { readonly item: Shown; readonly onTryAgain: () => void };

function FailureLine({ item: { name, progress }, onTryAgain }: FailureLineProps) {
  if (progress?.name !== 'failed') return null;
  return (
    <XStack {...endGoesBelow} items="center" columnGap="$2" minH="$true">
      <Problem
        {...textBeforeAnEnd()}
      >{t`${name} was not uploaded. ${{ reason: progress.problem }}`}</Problem>
      {progress.again ? (
        <Button aria-label={t`Upload ${name} again`} onPress={onTryAgain}>
          {t`Try again`}
        </Button>
      ) : null}
    </XStack>
  );
}

type AttachedStripProps = {
  readonly shown: readonly Shown[];
  readonly onRemove: (key: string) => void;
  readonly onTryAgain: (key: string) => void;
};

export function AttachedStrip({ shown, onRemove, onTryAgain }: AttachedStripProps) {
  const isCalm = useReducedMotion();
  const strip = useRef<ScrollViewInstance>(null);
  const seen = useRef(shown.length);
  const showNewest = () => {
    if (shown.length > seen.current) strip.current?.scrollToEnd({ animated: !isCalm });
    seen.current = shown.length;
  };
  return (
    <Reveal open={shown.length > 0} follows inGap="$2">
      <YStack gap="$2">
        <ScrollView
          ref={strip}
          horizontal
          onContentSizeChange={showNewest}
          showsHorizontalScrollIndicator={false}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{ gap: scale.space[2] }}
        >
          {shown.map((item) => (
            <Animated.View key={item.key} layout={gliding}>
              <FadeIn>
                <AttachedTile item={item} onRemove={() => onRemove(item.key)} />
              </FadeIn>
            </Animated.View>
          ))}
        </ScrollView>
        {shown.map((item) => (
          <FailureLine key={item.key} item={item} onTryAgain={() => onTryAgain(item.key)} />
        ))}
      </YStack>
    </Reveal>
  );
}
