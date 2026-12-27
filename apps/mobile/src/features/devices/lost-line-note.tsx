import type { Device } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

export function LostLineNote({ device }: { readonly device: Device }) {
  return (
    <Reveal open={device.lostLine === true} inGap="$4">
      <Text role="status" fontSize="$3" color="$textMuted">
        Tailscale there lost the line to its own server. Restart it if this stays.
      </Text>
    </Reveal>
  );
}
