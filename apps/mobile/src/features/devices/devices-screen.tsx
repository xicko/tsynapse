import { View } from 'tamagui';

import { PhoneTrouble } from '@/features/services/phone-trouble';
import { GroupedList } from '@/queries/grouped-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { ownerOf } from './device-facts';
import { deviceGroups } from './device-groups';
import { DeviceRow } from './device-row';
import { DevicesHeader } from './devices-header';
import { useDevices } from './devices-queries';

const noDevices = {
  title: 'No devices yet',
  message: 'The hub lists every device on your tailnet once it can reach Tailscale.',
};

export function DevicesScreen() {
  const query = useDevices();
  const now = useNow();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const devices = query.data;
  const own = devices?.find(({ current }) => current);

  return (
    <View flex={1} bg="$background">
      <PhoneTrouble />
      {devices && devices.length > 0 ? (
        <DevicesHeader devices={devices} refreshing={refreshing} onRefresh={refresh} />
      ) : null}
      <GroupedList
        query={query}
        loading="Fetching devices…"
        failed="Failed to load devices"
        empty={noDevices}
        keyOf={(device) => device.id}
        groupsOf={deviceGroups}
        renderItem={(device) => (
          <DeviceRow device={device} usualOwner={own && ownerOf(own)} now={now} />
        )}
      />
    </View>
  );
}
