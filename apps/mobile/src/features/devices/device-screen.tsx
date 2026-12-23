import { Button, EmptyState } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { isMissing } from '@/hub/is-missing';
import { BesideList } from '@/navigation/details/beside-list';
import { QueryView } from '@/queries/query-view';

import { DeviceDetails } from './device-details';
import { useDevice } from './devices-queries';

type DevicePageProps = { readonly deviceId: string; readonly leave: () => void };

export function DevicePage({ deviceId, leave }: DevicePageProps) {
  const query = useDevice(deviceId);
  if (isMissing(query.error)) {
    return (
      <EmptyState title="Device not found" message="It is not on your tailnet any more.">
        <Button onPress={leave}>Go to devices</Button>
      </EmptyState>
    );
  }
  return (
    <View flex={1} bg="$background">
      <QueryView query={query} loading="Loading the device…" failed="Could not load the device">
        {(device) => <DeviceDetails device={device} />}
      </QueryView>
    </View>
  );
}

export function DeviceScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  return (
    <BesideList list="/devices" itemId={deviceId}>
      <DevicePage deviceId={deviceId} leave={() => router.replace('/devices')} />
    </BesideList>
  );
}
