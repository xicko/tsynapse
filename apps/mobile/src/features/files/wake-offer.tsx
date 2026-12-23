import { Power } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { useDevices } from '@/features/devices/devices-queries';
import { macAddressOf } from '@/features/devices/mac-address';
import { useWake, type Sleeper } from '@/features/devices/use-wake';

import type { Computer } from './use-computers';

function WakeButton({ device }: { readonly device: Sleeper }) {
  const { wake, waking } = useWake(device);
  return (
    <Button icon={Power} busy={waking} onPress={wake}>
      {waking ? `Waking ${device.displayName}…` : `Wake ${device.displayName}`}
    </Button>
  );
}

export function WakeOffer({ computer }: { readonly computer: Computer | undefined }) {
  const { data: devices } = useDevices();
  const device = devices?.find(({ id }) => id === computer?.id);
  if (!device || computer?.connected || device.online || !macAddressOf(device)) return null;
  return <WakeButton device={device} />;
}
