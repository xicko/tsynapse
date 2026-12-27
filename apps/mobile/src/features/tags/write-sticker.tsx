import { ArrowLeft, Check, Nfc, PenLine, Repeat } from '@tamagui/lucide-icons';
import {
  Problem,
  scale,
  SheetButton,
  SheetButtons,
  SmoothHeight,
  Spoken,
  Swap,
  Text,
} from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, YStack } from 'tamagui';
import type { NfcTags } from 'tsynapse-native';

import { NfcOff } from './nfc-off';
import { useSticker, type StickerStep } from './use-sticker';

type SayingProps = {
  readonly icon: typeof Nfc;
  readonly title: string;
  readonly trouble?: string | undefined;
  readonly children: ReactNode;
};

function Saying({ icon: Icon, title, trouble, children }: SayingProps) {
  return (
    <Spoken role="status" items="center" gap="$3" py="$3">
      <View
        width="$10"
        height="$10"
        rounded="$round"
        items="center"
        justify="center"
        bg="$accentSurface"
      >
        <Icon size={scale.size[6]} color="$accentText" />
      </View>
      <Text text="center" fontSize="$5" fontWeight="600">
        {title}
      </Text>
      {trouble ? (
        <Problem text="center" maxW="$width.narrow">
          {trouble}
        </Problem>
      ) : null}
      <Text text="center" maxW="$width.narrow" color="$textMuted">
        {children}
      </Text>
    </Spoken>
  );
}

function Step({ step }: { readonly step: StickerStep }) {
  if (step.name === 'done') {
    return (
      <Saying icon={Check} title="The tag is ready">
        Hold the unlocked phone on it to try it. The app can stay closed.
      </Saying>
    );
  }
  if (step.name === 'asks') {
    return (
      <Saying icon={Nfc} title="This sticker is in use">
        {step.holdsTag
          ? 'It belongs to another tag of tsynapse. That tag does nothing any more when you write over it.'
          : 'Something else is stored on it, and it is gone when you write over it.'}
      </Saying>
    );
  }
  return (
    <Saying icon={Nfc} title="Hold the phone on the sticker" trouble={step.trouble}>
      Keep it still until the phone says that the tag is ready. Usual stickers do not work on metal.
    </Saying>
  );
}

type WriteStickerProps = {
  readonly nfc: NfcTags;
  readonly code: string;
  readonly onWritten: () => void;
  readonly onClose: () => void;
};

export function WriteSticker({ nfc, code, onWritten, onClose }: WriteStickerProps) {
  const { step, go } = useSticker(nfc, code, onWritten);
  return (
    <YStack gap="$4">
      <NfcOff />
      <SmoothHeight>
        <Swap at={step.name}>
          <Step step={step} />
        </Swap>
      </SmoothHeight>
      <SheetButtons>
        {step.name === 'asks' ? (
          <>
            <SheetButton icon="another" onPress={() => go(false)}>
              Take another
            </SheetButton>
            <SheetButton look="danger" icon="write" onPress={() => go(true)}>
              Write over it
            </SheetButton>
          </>
        ) : (
          <SheetButton
            look={step.name === 'done' ? 'primary' : 'secondary'}
            icon={step.name === 'done' ? 'agree' : 'dismiss'}
            onPress={onClose}
          >
            {step.name === 'done' ? 'Done' : 'Cancel'}
          </SheetButton>
        )}
      </SheetButtons>
    </YStack>
  );
}
