import { Reveal } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { Text } from 'tamagui';

import { useTailnetStore } from '@/hub/tailnet';

type ExitNodeNoteProps = Pick<ComponentProps<typeof Reveal>, 'inGap'> &
  Pick<ComponentProps<typeof Text>, 'px' | 'fontSize'>;

export function ExitNodeNote({ inGap, ...look }: ExitNodeNoteProps) {
  const exitNode = useTailnetStore((tailnet) => tailnet.exitNode);
  return (
    <Reveal open={exitNode} inGap={inGap}>
      <Text role="status" color="$textMuted" {...look}>
        All traffic of this device goes through an exit node of your tailnet.
      </Text>
    </Reveal>
  );
}
