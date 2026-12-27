import type { Paperclip } from '@tamagui/lucide-icons';
import { FadeIn, scale, Spoken, Text } from '@tsynapse/ui';
import { StyleSheet } from 'react-native';
import { View, XStack } from 'tamagui';

const inFront = [
  StyleSheet.absoluteFill,
  { zIndex: scale.zIndex.over, pointerEvents: 'none' },
] as const;

type DropHintProps = { readonly icon: typeof Paperclip; readonly children: string };

export function DropHint({ icon: Icon, children }: DropHintProps) {
  return (
    <FadeIn quick style={inFront}>
      <View
        position="absolute"
        t="$1.5"
        b="$1.5"
        l="$1.5"
        r="$1.5"
        borderWidth="$line.strong"
        borderColor="$accentText"
        rounded="$6"
      />
      <XStack flex={1} items="center" justify="center">
        <Spoken
          theme="accent"
          role="status"
          flexDirection="row"
          items="center"
          gap="$2"
          px="$4"
          minH="$true"
          rounded="$7"
          bg="$background"
        >
          <Icon size="$icon.standard" color="$color" />
          <Text color="$color" fontWeight="600">
            {children}
          </Text>
        </Spoken>
      </XStack>
    </FadeIn>
  );
}
