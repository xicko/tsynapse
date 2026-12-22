import { ApiError } from '@tsynapse/api';
import { EmptyState } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { Button, View } from 'tamagui';

import { QueryView } from '@/queries/query-view';

import { DeviceDetails } from './device-details';
import { useDevice } from './devices-queries';

function isGone(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}

export function DeviceScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const query = useDevice(deviceId);
  if (isGone(query.error)) {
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
