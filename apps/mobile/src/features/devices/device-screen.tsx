import { Button, EmptyState } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';

import { DeviceDetails } from './device-details';
import { useDevice } from './devices-queries';

export function DeviceScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const query = useDevice(deviceId);
  if (isMissing(query.error)) {
    return (
      <EmptyState title="Device not found" message="It is not on your tailnet any more.">
        <Button onPress={() => router.replace('/devices')}>Go to devices</Button>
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
