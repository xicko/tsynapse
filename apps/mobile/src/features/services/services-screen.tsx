import { t } from '@lingui/core/macro';
import { EmptyState, ErrorState, LoadingState } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { ScrollView } from 'tamagui';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { PageTitle } from '@/navigation/details/page-title';

import { CameraSection } from './camera/camera-section';
import { ConnectionSection } from './connection-section';
import { IphoneMessages } from './iphone-messages';
import { PermissionSections } from './permission-sections';
import { ScreenshotsSection } from './screenshots/screenshots-section';
import { useServiceState } from './service-state';
import { RootSection } from './root/root-section';
import { TailscaleSection } from './tailscale-section';
import { TransfersSection } from './transfers-section';
import { useBrowserOnIphone } from './use-browser-on-iphone';
import { WidgetsSection } from './widgets-section';
import { PairingSection } from './wireless-adb/pairing-section';
import { WirelessAdbSection } from './wireless-adb/wireless-adb-section';

function Services({ services }: { readonly services: BackgroundServices }) {
  const { data: state, error, refetch, refresh } = useServiceState(services);
  if (state) {
    return (
      <ScrollView bg="$background">
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
          {tsynapseNative.root && state.root ? (
            <RootSection phoneRoot={tsynapseNative.root} root={state.root} onChanged={refresh} />
          ) : null}
          <PermissionSections services={services} state={state} onChanged={refresh} />
          <ConnectionSection services={services} state={state} onChanged={refresh} />
          <TransfersSection services={services} state={state} onChanged={refresh} />
          {tsynapseNative.screenshots ? (
            <ScreenshotsSection screenshots={tsynapseNative.screenshots} />
          ) : null}
          {tsynapseNative.camera ? <CameraSection camera={tsynapseNative.camera} /> : null}
          {tsynapseNative.tailscale ? (
            <TailscaleSection tailscale={tsynapseNative.tailscale} state={state} />
          ) : null}
          {tsynapseNative.widgets ? <WidgetsSection widgets={tsynapseNative.widgets} /> : null}
          {tsynapseNative.wirelessAdb ? (
            <WirelessAdbSection wirelessAdb={tsynapseNative.wirelessAdb} root={state.root} />
          ) : null}
          {tsynapseNative.pairing && tsynapseNative.wirelessAdb ? (
            <PairingSection
              pairing={tsynapseNative.pairing}
              services={services}
              wirelessAdb={tsynapseNative.wirelessAdb}
            />
          ) : null}
        </PageColumn>
      </ScrollView>
    );
  }
  if (error) {
    return (
      <ErrorState
        title={t`Could not read the services`}
        message={t`Close the app and open it again if this stays.`}
        onRetry={() => void refetch()}
      />
    );
  }
  return <LoadingState message={t`Reading the services…`} />;
}

function OnIphone() {
  return (
    <>
      <PageTitle>{t`Push messages`}</PageTitle>
      <IphoneMessages />
    </>
  );
}

function InBrowser() {
  if (useBrowserOnIphone()) return <OnIphone />;
  return (
    <EmptyState
      title={t`Not in a browser`}
      message={t`These services belong to the Android app.`}
    />
  );
}

export function ServicesScreen() {
  const { services } = tsynapseNative;
  if (services) return <Services services={services} />;
  return Platform.OS === 'ios' ? <OnIphone /> : <InBrowser />;
}
