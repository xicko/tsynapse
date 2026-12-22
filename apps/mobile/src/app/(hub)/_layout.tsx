import { Stack } from 'expo-router';
import { SheetProvider } from 'react-native-actions-sheet';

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
  if (hubUrl === null) return <ConnectScreen />;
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
            <Stack.Screen name="services" options={{ title: 'Background Services' }} />
            <Stack.Screen name="settings" options={{ title: 'Settings' }} />
            <Stack.Screen name="nodes" options={{ title: 'Computers' }} />
            <Stack.Screen name="devices/[deviceId]" options={{ title: 'Device' }} />
            <Stack.Screen name="jobs/[jobId]" options={{ title: 'Cron' }} />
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
