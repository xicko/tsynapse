import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Reveal, Text } from '@tsynapse/ui';

export function LostLineNote({ device }: { readonly device: Device }) {
  return (
    <Reveal open={device.lostLine === true} inGap="$4">
      <Text
        role="status"
        fontSize="$3"
        color="$textMuted"
      >{t`Tailscale there lost the connection to its server. Restart it if this does not end.`}</Text>
    </Reveal>
  );
}
