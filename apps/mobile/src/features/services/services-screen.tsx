import { EmptyState, ErrorState, LoadingState } from '@tsynapse/ui';
import { ScrollView, YStack } from 'tamagui';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { ConnectionSection } from './connection-section';
import { PermissionSections } from './permission-sections';
import { useServiceState } from './service-state';
import { TailscaleSection } from './tailscale-section';
import { WirelessAdbSection } from './wireless-adb/wireless-adb-section';

function Services({ services }: { readonly services: BackgroundServices }) {
  const { data: state, error, refetch, refresh } = useServiceState(services);
  if (state) {
    return (
      <ScrollView bg="$background">
        <YStack p="$3" gap="$4">
          <PermissionSections services={services} state={state} onChanged={refresh} />
          <ConnectionSection services={services} state={state} onChanged={refresh} />
          {tsynapseNative.tailscale ? (
            <TailscaleSection tailscale={tsynapseNative.tailscale} state={state} />
          ) : null}
          {tsynapseNative.wirelessAdb ? (
            <WirelessAdbSection wirelessAdb={tsynapseNative.wirelessAdb} />
          ) : null}
        </YStack>
      </ScrollView>
    );
  }
  if (error) {
    return (
      <ErrorState
        title="Could not read the services"
        message="Close the app and open it again if this stays."
        onRetry={() => void refetch()}
      />
    );
  }
  return <LoadingState message="Reading the services…" />;
}

export function ServicesScreen() {
  const { services } = tsynapseNative;
  if (services) return <Services services={services} />;
  return (
    <EmptyState
      title="Only on Android"
      message="Notification mirroring and the connection service run on Android phones and tablets."
    />
  );
}
