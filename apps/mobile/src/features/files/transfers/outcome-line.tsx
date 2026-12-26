import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

import type { Outcome } from './download-deeds';

type OutcomeLineProps = { readonly outcome: Outcome | undefined; readonly centered?: boolean };

export function OutcomeLine({ outcome, centered = false }: OutcomeLineProps) {
  return (
    <Reveal open={outcome !== undefined} inGap="$3">
      <Text
        role={outcome?.failed ? 'alert' : 'status'}
        text={centered ? 'center' : 'left'}
        fontSize="$3"
        color={outcome?.failed ? '$dangerText' : '$textMuted'}
      >
        {outcome?.text}
      </Text>
    </Reveal>
  );
}
