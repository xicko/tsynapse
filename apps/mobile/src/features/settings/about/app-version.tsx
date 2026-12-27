import { t } from '@lingui/core/macro';
import { Group, Reveal, Row, Section, SwitchRow, Text } from '@tsynapse/ui';
import { useEffect } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative, type AppUpdates, type AppUpdateState } from 'tsynapse-native';

import { findShell } from '@/desktop/shell';
import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { openScreen } from '@/features/services/open-screen';
import { useTellMissing } from '@/queries/missing-parts';
import { ageText, compareReleases } from '@/releases/compare-releases';
import { ownRelease } from '@/releases/own-release';
import { updateText } from '@/releases/update-texts';
import { useAppUpdate } from '@/releases/use-app-update';

import { VersionLines } from './version-lines';

function Versions({ own }: { readonly own: string | undefined }) {
  const status = useHubStatus();
  useTellMissing(status, t`version of the hub`);
  const hub = status.data?.version;
  const different = ageText(compareReleases(ownRelease(), hub));
  return (
    <VersionLines>
      <Text fontSize="$2" color="$textMuted" select="text">
        {own ? t`This app: ${own}` : t`This app: version not known`}
      </Text>
      <Reveal open={hub !== undefined} inGap="$1">
        <Text fontSize="$2" color="$textMuted" select="text">
          {hub ? t`Hub: ${hub}` : null}
        </Text>
      </Reveal>
      <Reveal open={different !== undefined} inGap="$1">
        <Text fontSize="$2" color="$warningText">
          {different}
        </Text>
      </Reveal>
    </VersionLines>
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
            label={t`Update by itself`}
            icon="refresh"
            value={state.byItself}
            onChange={(on) => {
              updates.setByItself(on);
              onChanged();
            }}
          />
        ) : null}
        {follows && !state.mayInstall ? (
          <Row
            title={t`Allow to install updates`}
            icon="permission"
            onPress={() => openScreen(() => updates.openInstallPermission())}
          />
        ) : null}
        {told?.canPress ? (
          <Row
            title={t`Install now`}
            icon="download"
            trailing={null}
            onPress={updates.installNow}
          />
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
    <Section label={t`Version`}>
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
  if (findShell()) return null;
  return (
    <Section label={t`Version`}>
      <Versions own={ownRelease()} />
    </Section>
  );
}
