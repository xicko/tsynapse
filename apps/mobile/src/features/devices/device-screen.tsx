import { t } from '@lingui/core/macro';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { isMissing } from '@/hub/is-missing';
import { BesideList } from '@/navigation/details/beside-list';
import { QueryView } from '@/queries/query-view';

import { DeviceDetails } from './device-details';
import { useDevice } from './devices-queries';
import { GoneDevice } from './gone-computer';

type DevicePageProps = { readonly deviceId: string; readonly leave: () => void };

export function DevicePage({ deviceId, leave }: DevicePageProps) {
  const query = useDevice(deviceId);
  const { isLoading } = useNodes();
  if (isMissing(query.error)) {
    return <GoneDevice deviceId={deviceId} leave={leave} />;
  }
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={query}
        awaitsMore={isLoading}
        loading={t`Loading the device…`}
        failed={t`Could not load the device`}
      >
        {(device) => <DeviceDetails device={device} />}
      </QueryView>
    </View>
  );
}

export function DeviceScreen() {
  const { deviceId, tab } = useLocalSearchParams<{ deviceId: string; tab?: string }>();
  return (
    <BesideList list="/devices" itemId={deviceId} tab={tab}>
      <DevicePage deviceId={deviceId} leave={() => router.replace('/devices')} />
    </BesideList>
  );
}
