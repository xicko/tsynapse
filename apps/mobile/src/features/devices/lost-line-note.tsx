import type { Device } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

export function LostLineNote({ device }: { readonly device: Device }) {
  return (
    <Reveal open={device.lostLine === true} inGap="$4">
      <Text role="status" fontSize="$3" color="$textMuted">
        Tailscale has lost its line to its own server. Restart Tailscale on this computer if it
        stays.
      </Text>
    </Reveal>
  );
}
