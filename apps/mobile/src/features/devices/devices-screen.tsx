import { useState } from 'react';
import { View } from 'tamagui';

import { PhoneTrouble } from '@/features/services/phone-trouble';
import { QueryList } from '@/queries/query-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { DeviceCard } from './device-card';
import { orderDevices, type DeviceFilter } from './device-order';
import { DevicesHeader } from './devices-header';
import { useDevices } from './devices-queries';
import { useNow } from './use-now';

const minColumnWidth = 320;

const noDevices = {
  title: 'No devices yet',
  message: 'The hub lists every device on your tailnet once it can reach Tailscale.',
};

const noMatch = {
  title: 'No matching devices',
  message: 'No devices match the current filter.',
};

export function DevicesScreen() {
  const query = useDevices();
  const now = useNow();
  const [filter, setFilter] = useState<DeviceFilter>('all');
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const devices = query.data;
  const shown = devices && orderDevices(devices, filter);

  return (
    <View flex={1} bg="$background">
      <PhoneTrouble />
      {devices && shown && devices.length > 0 ? (
        <DevicesHeader
          devices={devices}
          shown={shown.length}
          filter={filter}
          onFilter={setFilter}
          refreshing={refreshing}
          onRefresh={refresh}
        />
      ) : null}
      <QueryList
        query={{ ...query, data: shown }}
        loading="Fetching devices…"
        failed="Failed to load devices"
        empty={devices && devices.length > 0 ? noMatch : noDevices}
        keyOf={(device) => device.id}
        renderItem={(device) => <DeviceCard device={device} now={now} />}
        minColumnWidth={minColumnWidth}
      />
    </View>
  );
}
