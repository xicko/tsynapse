import { Power } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';

import { useDevices } from '@/features/devices/devices-queries';
import { macAddressOf } from '@/features/devices/mac-address';
import { useWake, type Sleeper } from '@/features/devices/use-wake';
import { whyNobodyWakes } from '@/features/devices/wake-help';
import { wakeResultOf } from '@/features/devices/wake-result';

import type { FileTarget } from './use-recipients';

function WakeButton({ device }: { readonly device: Sleeper }) {
  const { wake, waking } = useWake(device);
  return (
    <Button icon={Power} busy={waking} onPress={wake}>
      {waking ? `Waking ${device.displayName}…` : `Wake ${device.displayName}`}
    </Button>
  );
}

type WakeOfferProps = {
  readonly computer: Pick<FileTarget, 'id' | 'connected'> | undefined;
  readonly inGap: '$2' | '$4';
};

export function WakeOffer({ computer, inGap }: WakeOfferProps) {
  const { data: devices } = useDevices();
  const device = devices?.find(({ id }) => id === computer?.id);
  const mayWake = device && !device.hostsHub && macAddressOf(device);
  const sleeps = mayWake && !computer?.connected && !device.online;
  const offered = sleeps && (!whyNobodyWakes(device) || wakeResultOf(device)?.open);
  return (
    <Reveal open={Boolean(offered)} inGap={inGap}>
      {device ? <WakeButton device={device} /> : null}
    </Reveal>
  );
}
