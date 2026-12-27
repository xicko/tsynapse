import { t } from '@lingui/core/macro';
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
  const typed = current?.config.adbPort;
  const port = typed ?? current?.foundAdbPort?.port;
  return { port, typed, isKnown: current !== undefined, save, saving };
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
        <Hint>
          {hub.typed === undefined
            ? t`The hub does not know port ${port} yet.`
            : t`The hub uses port ${{ port: hub.typed }}, because it was typed there.`}
        </Hint>
        <Button disabled={hub.saving} onPress={() => hub.save(port)}>
          {t`Tell the hub`}
        </Button>
      </>
    );
  }
  if (access === 'closed' && hub.typed === port) {
    return (
      <>
        <Hint>{t`Another app could answer on port ${port}.`}</Hint>
        <Button disabled={hub.saving} onPress={() => hub.save(0)}>
          {t`Remove it from the hub`}
        </Button>
      </>
    );
  }
  return null;
}
