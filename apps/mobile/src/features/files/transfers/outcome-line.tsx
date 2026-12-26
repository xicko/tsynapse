import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

import type { Outcome } from './download-deeds';

export function OutcomeLine({ outcome }: { readonly outcome: Outcome | undefined }) {
  return (
    <Reveal open={outcome !== undefined} inGap="$3">
      <Text
        role={outcome?.failed ? 'alert' : 'status'}
        fontSize="$3"
        color={outcome?.failed ? '$dangerText' : '$textMuted'}
      >
        {outcome?.text}
      </Text>
    </Reveal>
  );
}
