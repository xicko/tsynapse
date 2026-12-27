import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Activity, Info, SlidersHorizontal } from '@tamagui/lucide-icons';
import { endGoesBelow, Name, oneLineOrTwo, PageTabs, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useTabInAddress } from '@/components/tab-in-address';
import { takesDropsFor } from '@/features/files/drop-anywhere/takes-drops';
import { useNow } from '@/time/use-now';

import { OnlineBadge } from './device-badges';
import { ownerOf } from './device-facts';
import { DeviceFactsTab } from './device-facts-tab';
import { DeviceMark } from './device-mark';
import { DeviceNow } from './device-now';
import { DeviceSettings } from './device-settings';

type DeviceProps = { readonly device: Device };

const tabs = [
  { name: 'now', label: t`Now`, icon: Activity },
  { name: 'facts', label: t`Facts`, icon: Info },
  { name: 'settings', label: t`Settings`, icon: SlidersHorizontal },
] as const;

const parts = { now: DeviceNow, facts: DeviceFactsTab, settings: DeviceSettings } as const;

function Head({ device }: DeviceProps) {
  return (
    <XStack {...endGoesBelow} items="center" columnGap="$3">
      <DeviceMark device={device} comesClose />
      <YStack {...textBeforeAnEnd()}>
        <Name role="heading" fontSize="$7" fontWeight="700" lineHeight="$7" letterSpacing="$7">
          {device.displayName}
        </Name>
        <Text fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
          {ownerOf(device)}
        </Text>
        {device.hostsHub ? (
          <Text fontSize="$2" color="$textMuted">{t`The hub runs here`}</Text>
        ) : null}
      </YStack>
      <OnlineBadge online={device.online} isInUse={device.inUseSince !== undefined} />
    </XStack>
  );
}

export function DeviceDetails({ device }: DeviceProps) {
  const now = useNow();
  const [tab, setTab] = useTabInAddress(['now', 'facts', 'settings']);
  const Part = parts[tab];
  return (
    <View flex={1} bg="$background" {...takesDropsFor(device.id)}>
      <PageColumn kind="text" pt={pageEdge} pb="$2">
        <Head device={device} />
      </PageColumn>
      <PageTabs
        label={t`Parts of ${{ displayName: device.displayName }}`}
        tabs={tabs}
        selected={tab}
        onSelect={setTab}
      >
        <ScrollView key={tab}>
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow}>
            <Part device={device} now={now} />
          </PageColumn>
        </ScrollView>
      </PageTabs>
    </View>
  );
}
