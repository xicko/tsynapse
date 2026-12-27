import { t } from '@lingui/core/macro';
import { Reveal, Text } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { useHub } from '@/hub/hub-session';
import { useHubAddress } from '@/hub/use-hub-address';

type OtherAddressNoteProps = Pick<ComponentProps<typeof Reveal>, 'inGap'> &
  Pick<ComponentProps<typeof Text>, 'px' | 'fontSize'>;

export function OtherAddressNote({ inGap, ...look }: OtherAddressNoteProps) {
  const { hubUrl } = useHub();
  const address = useHubAddress();
  return (
    <Reveal open={address !== hubUrl} inGap={inGap}>
      <Text role="status" color="$textMuted" select="text" {...look}>
        {t`The app uses ${address} for now, because ${hubUrl} did not answer here. A VPN can cause that. Nothing has to be changed.`}
      </Text>
    </Reveal>
  );
}
