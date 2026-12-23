import { PhoneTrouble } from '@/features/services/phone-trouble';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { showItem, useShownItem } from '@/navigation/details/shown-item';
import { GroupedList } from '@/queries/grouped-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { ownerOf } from './device-facts';
import { deviceGroups } from './device-groups';
import { DeviceRow } from './device-row';
import { DevicePage } from './device-screen';
import { DevicesHeader } from './devices-header';
import { useDevices } from './devices-queries';

const noDevice = {
  title: 'Choose a device',
  message: 'Its facts and controls appear here.',
};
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
  const { shown, isShown } = useShownItem();

  return (
    <ListAndDetails
      shown={shown}
      nothing={noDevice}
      details={(id) => <DevicePage deviceId={id} leave={() => showItem(undefined)} />}
    >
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
          <DeviceRow
            device={device}
            usualOwner={own && ownerOf(own)}
            now={now}
            shown={isShown(device.id)}
          />
        )}
      />
    </ListAndDetails>
  );
}
