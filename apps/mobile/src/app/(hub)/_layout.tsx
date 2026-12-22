import { Stack } from 'expo-router';
import { SheetProvider } from 'react-native-actions-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { DesktopNotifications } from '@/desktop/desktop-notifications';
import { ConnectionToasts } from '@/events/connection-toasts';
import { ConnectScreen } from '@/features/connect/connect-screen';
import { TransferRunner } from '@/features/files/transfers/transfer-runner';
import { PhoneServices } from '@/features/services/phone-services';
import { HubSessionProvider } from '@/hub/hub-session';
import { useHubStore } from '@/hub/hub-store';
import { LockGate } from '@/lock/lock-gate';
import { BackButton, BackOrTo } from '@/navigation/back-button';
import { AppSheets } from '@/sheets/app-sheets';
import { headerOptions } from '@/theme/app-theme';

export { AppErrorBoundary as ErrorBoundary } from '@/components/app-error-boundary';

const pageOptions = { ...headerOptions, headerLeft: BackButton, animation: 'fade' } as const;

function BackToAgents() {
  return <BackOrTo fallback="/agents" />;
}

function agentPage(title: string) {
  return { title, headerLeft: BackToAgents };
}

export default function HubLayout() {
  const hubUrl = useHubStore((state) => state.hubUrl);
  const { bottom } = useSafeAreaInsets();
  if (hubUrl === null) return <ConnectScreen />;
  const page = (title: string) => ({ title, contentStyle: { paddingBottom: bottom } });
  return (
    <LockGate>
      <HubSessionProvider key={hubUrl} hubUrl={hubUrl}>
        <SheetProvider>
          <ConnectionToasts />
          <TransferRunner />
          <DesktopNotifications />
          <Stack screenOptions={pageOptions}>
            <Stack.Screen name="index" options={{ headerShown: false }} />
            <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
            <Stack.Screen name="services" options={page('Background Services')} />
            <Stack.Screen name="settings" options={page('Settings')} />
            <Stack.Screen name="nodes" options={page('Computers')} />
            <Stack.Screen name="devices/[deviceId]" options={page('Device')} />
            <Stack.Screen name="jobs/[jobId]" options={page('Cron')} />
            <Stack.Screen name="agents/start" options={agentPage('Start an agent')} />
            <Stack.Screen name="agents/[sessionId]" options={agentPage('Agent')} />
            <Stack.Screen name="agents/approvals/[approvalId]" options={agentPage('Request')} />
          </Stack>
          <AppSheets />
          <PhoneServices />
        </SheetProvider>
      </HubSessionProvider>
    </LockGate>
  );
}
