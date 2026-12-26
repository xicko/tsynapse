import { Mic } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { View } from 'tamagui';

import type { Voice } from './use-voice';

type MicrophoneButtonProps = { readonly voice: Voice; readonly label?: string };

export function MicrophoneButton({ voice, label = 'Speak a message' }: MicrophoneButtonProps) {
  const { doing, speak } = voice;
  return (
    <View position="absolute" r={0} b={0}>
      <Button
        look="ghost"
        width={44}
        height={44}
        p={0}
        aria-label={label}
        icon={<Mic size={20} color="$textMuted" />}
        busy={doing?.name === 'starting'}
        disabled={doing !== undefined}
        onPress={speak}
      />
    </View>
  );
}
