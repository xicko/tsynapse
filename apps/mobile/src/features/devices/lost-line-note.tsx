import type { Device } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

export function LostLineNote({ device }: { readonly device: Device }) {
  return (
    <Reveal open={device.lostLine === true} inGap="$4">
      <Text role="status" fontSize="$3" color="$textMuted">
        Tailscale lost its line there. Restart it on this computer if this stays.
      </Text>
    </Reveal>
  );
}
