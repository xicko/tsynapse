import { Button } from '@tsynapse/ui';
import type { WirelessAdbState } from 'tsynapse-native';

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

export type HubPortState = ReturnType<typeof useHubPort>;

type HubPortProps = Pick<WirelessAdbState, 'access' | 'port'> & {
  readonly hub: HubPortState;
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
        <Hint>
          {`The hub still uses port ${port} for this phone, and another app could answer there.`}
        </Hint>
        <Button disabled={hub.saving} onPress={() => hub.save(0)}>
          Remove the port from the hub
        </Button>
      </>
    );
  }
  return null;
}
