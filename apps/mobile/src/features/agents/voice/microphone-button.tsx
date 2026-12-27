import { t } from '@lingui/core/macro';
import { Mic } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { View } from 'tamagui';

import type { Voice } from './use-voice';

type MicrophoneButtonProps = { readonly voice: Voice; readonly label?: string };

export function MicrophoneButton({ voice, label = t`Speak a message` }: MicrophoneButtonProps) {
  const { doing, speak } = voice;
  return (
    <View position="absolute" r={0} b={0}>
      <IconButton
        label={label}
        icon={Mic}
        iconColor="$textMuted"
        busy={doing?.name === 'starting'}
        disabled={doing !== undefined}
        onPress={speak}
      />
    </View>
  );
}
