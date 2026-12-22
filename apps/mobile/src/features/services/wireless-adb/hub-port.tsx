import type { WirelessAdbState } from 'tsynapse-native';
import { Button } from 'tamagui';

import { useChangeConfig } from '@/features/devices/device-config';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { Hint } from '../service-rows';

export function useHubPort() {
  const { current } = useTailnetDevices();
  const { change, saving } = useChangeConfig(current?.id ?? '');
  const save = (adbPort: number) => {
    if (current) void change({ adbPort });
  };
  return { port: current?.config.adbPort, isKnown: current !== undefined, save, saving };
}

type HubPortProps = Pick<WirelessAdbState, 'access' | 'port'> & {
  readonly hub: ReturnType<typeof useHubPort>;
};

export function HubPort({ access, port, hub }: HubPortProps) {
  if (!hub.isKnown) return null;
  if (access === 'tailnet' && hub.port !== port) {
    return (
      <>
        <Hint>{`The hub does not know port ${port} yet.`}</Hint>
        <Button disabled={hub.saving} onPress={() => hub.save(port)}>
          Tell the hub
        </Button>
      </>
    );
  }
  if (access === 'closed' && hub.port === port) {
    return (
      <>
        <Hint>{`The hub still uses port ${port} for this phone.`}</Hint>
        <Button disabled={hub.saving} onPress={() => hub.save(0)}>
          Remove the port from the hub
        </Button>
      </>
    );
  }
  return null;
}
