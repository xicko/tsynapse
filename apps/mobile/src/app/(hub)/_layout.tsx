import { t } from '@lingui/core/macro';
import { Stack } from 'expo-router';
import type { ReactElement } from 'react';
import { Platform, StyleSheet, type StyleProp, type ViewStyle } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { WaitingChanges } from '@/changes/waiting-changes';
import { RestWatch } from '@/desktop/rest/rest-watch';
import { ConnectionWatch } from '@/events/connection-watch';
import { alwaysAllowed } from '@/features/agents/always/always-words';
import { NewRequestWatch } from '@/features/agents/approvals/new-requests';
import { LeftRecordings } from '@/features/agents/voice/left-recordings';
import { WaysToSend } from '@/features/clipboard/ways-to-send';
import { ConnectScreen } from '@/features/connect/connect-screen';
import { LoginGate } from '@/features/connect/login-gate';
import { OwnBattery } from '@/features/devices/own-battery';
import { leftByAgents } from '@/features/devices/left-by-agents/left-by-agents-words';
import { JobWatch } from '@/features/explorer/job-watch';
import { allPlaces, folderIdOf } from '@/features/explorer/spot';
import { DropAnywhere } from '@/features/files/drop-anywhere/drop-anywhere';
import { TransferRunner } from '@/features/files/transfers/transfer-runner';
import { NoteRunner } from '@/features/notes/waiting/note-runner';
import { PhoneServices } from '@/features/services/phone-services';
import { UnsentAnswers } from '@/features/services/unsent-answers';
import { TellLanguage } from '@/features/settings/tell-language';
import { TellTimeZone } from '@/features/settings/tell-time-zone';
import { thisDevice } from '@/features/settings/this-device/this-device';
import { ShareReceiver } from '@/features/share/share-receiver';
import { HubSessionProvider } from '@/hub/hub-session';
import { useHubStore } from '@/hub/hub-store';
import { LockGate } from '@/lock/lock-gate';
import { AboveSystemBar } from '@/navigation/above-system-bar';
import { BackButton, BackOrTo } from '@/navigation/back-button';
import { useConnectionTitle } from '@/navigation/connection-title';
import { AppShortcuts } from '@/keyboard/app-shortcuts';
import { PageFrame } from '@/navigation/page-frame';
import { useTitlePlace } from '@/navigation/use-title-place';
import { WithSidebar } from '@/navigation/with-sidebar';
import { NewPageWatch } from '@/page/new-page-watch';
import { ScreensEarly } from '@/page/screens-early';
import { Errands } from '@/palette/errands';
import { PaletteHost } from '@/palette/palette-host';
import { AppUpdateWatch } from '@/releases/app-update-watch';
import { UpdateQuestion } from '@/releases/update-question';
import { HearsPage } from '@/queries/hears-page';
import { AppSheets } from '@/sheets/app-sheets';
import { headerOptions } from '@/theme/app-theme';

export { AppErrorBoundary as ErrorBoundary } from '@/components/app-error-boundary';

const pageOptions = { ...headerOptions, headerLeft: BackButton } as const;

type StackPageProps = {
  readonly options: {
    readonly title?: string;
    readonly headerShown?: boolean;
    readonly contentStyle?: StyleProp<ViewStyle>;
  };
  readonly children: ReactElement;
};

function StackPage({ options, children }: StackPageProps) {
  if (options.headerShown === false) return children;
  const keepsRoom = StyleSheet.flatten(options.contentStyle)?.paddingBottom !== undefined;
  return (
    <PageFrame options={options}>
      {keepsRoom ? <AboveSystemBar>{children}</AboveSystemBar> : children}
    </PageFrame>
  );
}

const noBackButton = () => null;

const servicesTitle = Platform.OS === 'ios' ? t`Push messages` : t`Background services`;

function BackToAgents() {
  return <BackOrTo fallback="/agents" />;
}

function BackToFiles() {
  return <BackOrTo fallback="/storage" />;
}

function BackToPlaces() {
  return <BackOrTo fallback={allPlaces()} />;
}

function BackToNotifications() {
  return <BackOrTo fallback="/notifications" />;
}

function BackToSecurity() {
  return <BackOrTo fallback="/settings/security" />;
}

function BackToComponents() {
  return <BackOrTo fallback="/settings/components" />;
}

function agentPage(title: string) {
  return { title, headerLeft: BackToAgents };
}

function HubPages() {
  const { bottom } = useSafeAreaInsets();
  const isCalm = useReducedMotion();
  const titlePlace = useTitlePlace();
  const connectionTitle = useConnectionTitle();
  const page = (title: string) => ({ title, contentStyle: { paddingBottom: bottom } });
  return (
    <Stack
      screenOptions={{
        ...pageOptions,
        ...titlePlace,
        ...connectionTitle,
        animation: isCalm ? 'none' : 'fade',
      }}
      screenLayout={StackPage}
    >
      <Stack.Screen name="index" options={{ headerShown: false }} />
      <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
      <Stack.Screen name="services" options={page(servicesTitle)} />
      <Stack.Screen name="settings" options={page(t`Settings`)} />
      <Stack.Screen name="settings/about" options={page(t`About`)} />
      <Stack.Screen name="settings/agents" options={page(t`Settings for agents`)} />
      <Stack.Screen name="settings/agent-apps" options={page(t`Apps for agents`)} />
      <Stack.Screen name="settings/allowed-commands" options={page(alwaysAllowed)} />
      <Stack.Screen name="settings/audit-log" options={page(t`Audit log`)} />
      <Stack.Screen name="settings/components/index" options={page(t`Components`)} />
      <Stack.Screen
        name="settings/components/[category]"
        options={{ ...page(t`Components`), headerLeft: BackToComponents }}
      />
      <Stack.Screen name="settings/instructions" options={page(t`Instructions`)} />
      <Stack.Screen name="settings/licenses" options={page(t`Licenses`)} />
      <Stack.Screen name="settings/messages" options={page(t`Messages`)} />
      <Stack.Screen name="settings/noted" options={page(t`What is noted`)} />
      <Stack.Screen name="settings/security" options={page(t`Security`)} />
      <Stack.Screen name="settings/skills" options={page(t`Skills and MCP servers`)} />
      <Stack.Screen name="settings/this-device" options={page(thisDevice().title)} />
      <Stack.Screen name="settings/tags" options={page(t`NFC tags`)} />
      <Stack.Screen
        name="setup"
        options={{ ...page(t`Set up this phone`), headerLeft: noBackButton }}
      />
      <Stack.Screen name="hub" options={page(t`Hub`)} />
      <Stack.Screen name="hub/backups" options={page(t`Backups`)} />
      <Stack.Screen
        name="consents/[consentId]"
        options={{ ...page(t`Request`), headerLeft: BackToSecurity }}
      />
      <Stack.Screen name="shell" options={page(t`Phone control`)} />
      <Stack.Screen name="devices/[deviceId]" options={page(t`Device`)} />
      <Stack.Screen name="devices/camera/[deviceId]" options={{ title: t`Camera` }} />
      <Stack.Screen name="devices/programs/[deviceId]" options={page(t`Installed programs`)} />
      <Stack.Screen name="devices/location/[deviceId]" options={page(t`Mock location`)} />
      <Stack.Screen name="devices/left/[deviceId]" options={page(leftByAgents)} />
      <Stack.Screen
        name="devices/set-up/[deviceId]"
        options={page(t`Set up like another computer`)}
      />
      <Stack.Screen name="message/[deviceId]" options={page(t`Chat`)} />
      <Stack.Screen name="jobs/[jobId]" options={page(t`Schedule`)} />
      <Stack.Screen name="rules/[ruleId]" options={page(t`Rule`)} />
      <Stack.Screen
        name="find"
        options={{ title: t`Search all computers`, headerLeft: BackToFiles }}
      />
      <Stack.Screen
        name="folders"
        options={{ title: t`Synced folders`, headerLeft: BackToFiles }}
      />
      <Stack.Screen
        name="storage/pages/[fileId]"
        options={{ title: t`Page`, headerLeft: BackToFiles }}
      />
      <Stack.Screen
        name="storage/browse"
        dangerouslySingular={folderIdOf}
        options={{ ...page(t`Files`), headerLeft: BackToPlaces }}
      />
      <Stack.Screen
        name="notifications/blocked"
        options={{ title: t`Blocked apps and words`, headerLeft: BackToNotifications }}
      />
      <Stack.Screen
        name="notifications/never-opened"
        options={{ title: t`Often, and never opened`, headerLeft: BackToNotifications }}
      />
      <Stack.Screen name="agents/away" options={agentPage(t`While you were away`)} />
      <Stack.Screen name="agents/in-tmux" options={agentPage(t`In tmux`)} />
      <Stack.Screen name="agents/start" options={agentPage(t`Start an agent`)} />
      <Stack.Screen name="agents/[sessionId]" options={agentPage(t`Agent`)} />
      <Stack.Screen name="agents/changes/[sessionId]" options={agentPage(t`Changes`)} />
      <Stack.Screen name="agents/helpers/[sessionId]/[helperId]" options={agentPage(t`Helper`)} />
      <Stack.Screen
        name="agents/conversations/[nodeId]/[conversationId]"
        options={agentPage(t`Conversation`)}
      />
      <Stack.Screen name="agents/pages/[sessionId]/[pageId]" options={agentPage(t`Page`)} />
      <Stack.Screen name="agents/projects/[projectId]" options={agentPage(t`Project`)} />
      <Stack.Screen name="agents/pulls/[projectId]/index" options={agentPage(t`Pull requests`)} />
      <Stack.Screen name="agents/pulls/[projectId]/[number]" options={agentPage(t`Pull request`)} />
      <Stack.Screen name="agents/approvals/[approvalId]" options={agentPage(t`Request`)} />
    </Stack>
  );
}

export default function HubLayout() {
  const hubUrl = useHubStore((state) => state.hubUrl);
  if (hubUrl === null) return <ConnectScreen />;
  return (
    <LockGate>
      <HubSessionProvider key={hubUrl} hubUrl={hubUrl}>
        <WaitingChanges>
          <HearsPage>
            <TransferRunner />
            <NoteRunner />
            <JobWatch />
            <UnsentAnswers />
            <LeftRecordings />
            <ConnectionWatch>
              <LoginGate>
                <WithSidebar>
                  <HubPages />
                </WithSidebar>
              </LoginGate>
            </ConnectionWatch>
            <AppSheets />
            <PaletteHost />
            <AppShortcuts />
            <Errands />
            <PhoneServices />
            <ShareReceiver />
            <WaysToSend />
            <DropAnywhere />
            <NewRequestWatch />
            <NewPageWatch />
            <RestWatch />
            <ScreensEarly />
            <AppUpdateWatch />
            <UpdateQuestion />
            <OwnBattery />
            <TellTimeZone />
            <TellLanguage />
          </HearsPage>
        </WaitingChanges>
      </HubSessionProvider>
    </LockGate>
  );
}
