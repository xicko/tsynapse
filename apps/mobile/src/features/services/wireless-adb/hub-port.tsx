import { t } from '@lingui/core/macro';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';
import type { WirelessAdbState } from 'tsynapse-native';

import { useChangeConfig } from '@/features/devices/device-config';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';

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
  readonly busy: boolean;
};

type Repair = { readonly why: string; readonly label: string; readonly port: number };

function repairOf({ access, port, hub }: Omit<HubPortProps, 'busy'>): Repair | undefined {
  if (!hub.isKnown) return undefined;
  if (access === 'tailnet' && hub.port !== port) {
    const why =
      hub.typed === undefined
        ? t`The hub does not know port ${port} yet.`
        : t`The hub uses port ${{ port: hub.typed }}, because it was typed there.`;
    return { why, label: t`Tell the hub`, port };
  }
  if (access === 'closed' && hub.typed === port) {
    const why = t`Another app could answer on port ${port}.`;
    return { why, label: t`Remove it from the hub`, port: 0 };
  }
  return undefined;
}

export function HubPort({ busy, ...asked }: HubPortProps) {
  const { hub } = asked;
  const repair = repairOf(asked);
  return (
    <Reveal open={repair !== undefined} inGap="$2">
      {repair ? (
        <YStack gap="$2">
          <Hint>{repair.why}</Hint>
          <Button disabled={busy || hub.saving} onPress={() => hub.save(repair.port)}>
            {repair.label}
          </Button>
        </YStack>
      ) : null}
    </Reveal>
  );
}
