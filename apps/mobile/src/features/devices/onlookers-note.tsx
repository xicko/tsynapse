import type { Device } from '@tsynapse/api';
import { ScanEye } from '@tamagui/lucide-icons';
import { Reveal, Spoken, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { onlookersOf } from './onlookers';

type OnlookersNoteProps = { readonly device: Device; readonly now: number };

export function OnlookersNote({ device, now }: OnlookersNoteProps) {
  const said = onlookersOf(device, now);
  return (
    <Reveal open={said.length > 0} inGap="$4">
      <Spoken role="status" gap="$2">
        {said.map((text) => (
          <XStack key={text} gap="$2">
            <ScanEye aria-hidden size="$icon.standard" color="$accent" />
            <Text flex={1} fontSize="$3">
              {text}
            </Text>
          </XStack>
        ))}
      </Spoken>
    </Reveal>
  );
}
