import { Split } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';

import type { Answer } from './fork-queries';
import { openFork } from './open-fork';

type GoOnButtonProps = {
  readonly answer: Answer;
  readonly offered: boolean;
  readonly inGap: '$0' | '$3';
};

export function GoOnButton({ answer, offered, inGap }: GoOnButtonProps) {
  const [wasOffered, setWasOffered] = useState(offered);
  if (offered && !wasOffered) setWasOffered(true);
  return (
    <Reveal open={wasOffered} inGap={inGap}>
      <View items="flex-start">
        <Button
          look="outline"
          icon={Split}
          color="$textMuted"
          aria-label="Go on from here in a new session"
          aria-haspopup="dialog"
          disabled={!offered}
          onPress={() => openFork(answer)}
        >
          Go on from here
        </Button>
      </View>
    </Reveal>
  );
}
