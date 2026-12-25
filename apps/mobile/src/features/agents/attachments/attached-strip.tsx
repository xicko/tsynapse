import { X } from '@tamagui/lucide-icons';
import { Button, FadeIn, motion, Reveal, settle } from '@tsynapse/ui';
import { useRef } from 'react';
import { ScrollView, type ScrollViewInstance } from 'react-native';
import Animated, { Easing, LinearTransition } from 'react-native-reanimated';
import { Text, View, XStack, YStack } from 'tamagui';

import { reachable } from '@/components/reachable';
import { ProgressBar } from '@/features/files/progress-bar';
import { useHubAddress } from '@/hub/use-hub-address';

import { attachmentAddress } from './attachment';
import { AttachmentTile } from './attachment-tile';
import { addressOfCopy } from './on-device/copies';
import type { Shown } from './use-attachments';

const side = 80;
const gliding = LinearTransition.duration(motion.standard).easing(Easing.bezier(...settle));

type TileProps = { readonly item: Shown; readonly onRemove: () => void };

function RemoveButton({ name, onPress }: { readonly name: string; readonly onPress: () => void }) {
  return (
    <View
      role="button"
      {...reachable}
      aria-label={`Remove ${name}`}
      position="absolute"
      t={0}
      r={0}
      width={44}
      height={44}
      p={4}
      items="flex-end"
      cursor="pointer"
      group
      pressStyle={{ opacity: 0.6 }}
      onPress={onPress}
    >
      <View width={24} height={24} rounded={12} items="center" justify="center" bg="$raised">
        <X size={14} color="$color" />
      </View>
    </View>
  );
}

function AttachedTile({ item, onRemove }: TileProps) {
  const hubAddress = useHubAddress();
  const { key, id, name, progress } = item;
  const address = addressOfCopy(key) ?? (id && attachmentAddress(hubAddress, id));
  const share = progress?.name === 'uploading' ? progress.share : 0;
  return (
    <AttachmentTile
      attachment={item}
      address={address}
      side={side}
      bad={progress?.name === 'failed'}
    >
      {progress && progress.name !== 'failed' ? (
        <View position="absolute" l={6} r={6} b={6} pointerEvents="none">
          <FadeIn>
            <ProgressBar label={`Upload of ${name}`} percent={Math.round(share * 100)} />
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
    <XStack items="center" gap="$2" minH={44}>
      <Text role="alert" flex={1} fontSize="$2" color="$dangerText">
        {`${name} was not uploaded. ${progress.problem}`}
      </Text>
      {progress.again ? (
        <Button aria-label={`Upload ${name} again`} onPress={onTryAgain}>
          Try again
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
  const strip = useRef<ScrollViewInstance>(null);
  const seen = useRef(shown.length);
  const showNewest = () => {
    if (shown.length > seen.current) strip.current?.scrollToEnd({ animated: true });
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
          contentContainerStyle={{ gap: 8 }}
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
