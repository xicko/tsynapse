import { t } from '@lingui/core/macro';
import { Group, Reveal, Row, Section, SwitchRow, Text } from '@tsynapse/ui';
import { useEffect } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative, type AppUpdates, type AppUpdateState } from 'tsynapse-native';

import { findShell } from '@/desktop/shell';
import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { openScreen } from '@/features/services/open-screen';
import { useTellMissing } from '@/queries/missing-parts';
import { ageText, compareReleases, type Age } from '@/releases/compare-releases';
import { ownRelease } from '@/releases/own-release';
import { updateText } from '@/releases/update-texts';
import { useAppUpdate } from '@/releases/use-app-update';

import { VersionLines } from './version-lines';

const useAge = () => compareReleases(ownRelease(), useHubStatus().data?.version);

type VersionsProps = { readonly own: string | undefined; readonly isCurrent?: boolean };

function Versions({ own, isCurrent = false }: VersionsProps) {
  const status = useHubStatus();
  useTellMissing(status, t`version of the hub`);
  const hub = status.data?.version;
  const age = useAge();
  const different = isCurrent && age !== 'newer' ? undefined : ageText(age);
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
  readonly age: Age;
  readonly onChanged: () => void;
};

const cannotFollow = ['test-build', 'other-key'];

function UpdateActions({ updates, state, age, onChanged }: UpdateActionsProps) {
  const told = updateText(state, age);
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
        <Reveal open={follows && !state.mayInstall}>
          <Row
            title={t`Allow to install updates`}
            icon="permission"
            onPress={() => openScreen(() => updates.openInstallPermission())}
          />
        </Reveal>
        <Reveal open={told?.canPress === true}>
          <Row
            title={t`Install now`}
            icon="download"
            trailing={null}
            onPress={updates.installNow}
          />
        </Reveal>
      </Group>
      <Reveal open={told !== undefined} inGap="$2">
        {told ? (
          <Text px="$1" fontSize="$2" color={told.tone} aria-live="polite" select="text">
            {told.text}
          </Text>
        ) : null}
      </Reveal>
    </YStack>
  );
}

function AndroidVersion({ updates }: { readonly updates: AppUpdates }) {
  const { state, refresh } = useAppUpdate(updates);
  const age = useAge();
  useEffect(() => {
    updates.look();
  }, [updates]);
  return (
    <Section label={t`Version`}>
      <Versions own={state?.versionName} isCurrent={state?.step === 'current'} />
      <Reveal open={state !== undefined} inGap="$2">
        {state ? (
          <UpdateActions updates={updates} state={state} age={age} onChanged={refresh} />
        ) : null}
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
