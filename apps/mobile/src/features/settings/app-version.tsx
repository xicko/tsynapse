import { Download, ShieldCheck } from '@tamagui/lucide-icons';
import { Group, Reveal, Row, Section, SwitchRow } from '@tsynapse/ui';
import { useEffect } from 'react';
import { Platform } from 'react-native';
import { Text, YStack } from 'tamagui';
import { tsynapseNative, type AppUpdates, type AppUpdateState } from 'tsynapse-native';

import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { openScreen } from '@/features/services/open-screen';
import { ageText, compareReleases } from '@/releases/compare-releases';
import { ownRelease } from '@/releases/own-release';
import { updateText } from '@/releases/update-texts';
import { useAppUpdate } from '@/releases/use-app-update';

function Versions({ own }: { readonly own: string | undefined }) {
  const hub = useHubStatus().data?.version;
  const different = ageText(compareReleases(ownRelease(), hub));
  return (
    <YStack px="$1" gap="$1">
      <Text fontSize="$2" color="$textMuted" select="text">
        {`This app: ${own ?? 'version not known'}`}
      </Text>
      <Reveal open={hub !== undefined} inGap="$1">
        <Text fontSize="$2" color="$textMuted" select="text">
          {`Hub: ${hub}`}
        </Text>
      </Reveal>
      <Reveal open={different !== undefined} inGap="$1">
        <Text fontSize="$2" color="$warningText">
          {different}
        </Text>
      </Reveal>
    </YStack>
  );
}

type UpdateActionsProps = {
  readonly updates: AppUpdates;
  readonly state: AppUpdateState;
  readonly onChanged: () => void;
};

const cannotFollow = ['test-build', 'other-key'];

function UpdateActions({ updates, state, onChanged }: UpdateActionsProps) {
  const told = updateText(state);
  const follows = !cannotFollow.includes(state.step);
  return (
    <YStack gap="$2">
      <Group>
        {follows ? (
          <SwitchRow
            label="Update by itself"
            hint={state.byItself ? undefined : 'It stays on its version'}
            value={state.byItself}
            onChange={(on) => {
              updates.setByItself(on);
              onChanged();
            }}
          />
        ) : null}
        {follows && !state.mayInstall ? (
          <Row
            title="Allow this app to install its updates"
            icon={ShieldCheck}
            onPress={() => openScreen(() => updates.openInstallPermission())}
          />
        ) : null}
        {told?.canPress ? (
          <Row title="Install now" icon={Download} trailing={null} onPress={updates.installNow} />
        ) : null}
      </Group>
      {told ? (
        <Text px="$1" fontSize="$2" color={told.tone} aria-live="polite" select="text">
          {told.text}
        </Text>
      ) : null}
    </YStack>
  );
}

function AndroidVersion({ updates }: { readonly updates: AppUpdates }) {
  const { state, refresh } = useAppUpdate(updates);
  useEffect(() => {
    updates.look();
  }, [updates]);
  return (
    <Section label="Version">
      <Versions own={state?.versionName} />
      <Reveal open={state !== undefined} inGap="$2">
        {state ? <UpdateActions updates={updates} state={state} onChanged={refresh} /> : null}
      </Reveal>
    </Section>
  );
}

export function AppVersion() {
  const { updates } = tsynapseNative;
  if (updates) return <AndroidVersion updates={updates} />;
  if (Platform.OS !== 'ios') return null;
  return (
    <Section label="Version">
      <Versions own={ownRelease()} />
    </Section>
  );
}
