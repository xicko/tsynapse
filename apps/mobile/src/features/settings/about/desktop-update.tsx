import { t } from '@lingui/core/macro';
import { Download, RefreshCw } from '@tamagui/lucide-icons';
import { Group, Reveal, Section, Text } from '@tsynapse/ui';

import { WideButton } from '@/components/wide-button';
import type { DesktopShell, DesktopState, DesktopUpdate } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { ageText, compareReleases } from '@/releases/compare-releases';

import { DesktopSwitch } from '../desktop-switch';
import { useDesktopAction } from '../use-desktop-action';
import { VersionLines } from './version-lines';

type DesktopVersionProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

const howToGet = t`The hub has no newer app for this system.`;
const newestForMacs = t`This is the newest app for a Mac that the hub has.`;
const cannotFollow = t`This copy cannot update itself. Install the app of the hub once.`;

function progress(update: DesktopUpdate): string | undefined {
  switch (update.step) {
    case 'unknown':
    case 'nothing-newer':
      return undefined;
    case 'hub-away': {
      const { reason } = update;
      return t`Could not look for a new version: ${reason}.`;
    }
    case 'on-hub': {
      const { release } = update;
      return t`Version ${release} is on the hub.`;
    }
    case 'put-off': {
      const { release } = update;
      return t`Version ${release} waits, because you chose later. The app asks again tomorrow.`;
    }
    case 'downloading': {
      const { release, percent } = update;
      return t`Version ${release} is downloading, ${percent}%.`;
    }
    case 'ready': {
      const { release, reason } = update;
      return t`Version ${release} is ready and waits: ${reason}.`;
    }
    case 'installing': {
      const { release } = update;
      return t`Version ${release} is being installed. The app starts again.`;
    }
    case 'failed': {
      const { release, reason } = update;
      return t`Version ${release} was not installed: ${reason}.`;
    }
  }
}

const canBeInstalled = ({ step }: DesktopUpdate) =>
  step === 'on-hub' || step === 'put-off' || step === 'ready' || step === 'failed';

const isBusy = ({ step }: DesktopUpdate) => step === 'downloading' || step === 'installing';

function UpdateButton({ shell, state }: DesktopVersionProps) {
  const { busy, run } = useDesktopAction(t`Updates`);
  const isUnderWay = isBusy(state.update);
  const installs = isUnderWay || canBeInstalled(state.update);
  return (
    <WideButton
      icon={installs ? Download : RefreshCw}
      busy={busy || isUnderWay}
      onPress={() => run(installs ? shell.installUpdate : shell.checkForUpdate)}
    >
      {installs ? t`Install and start again` : t`Look for an update`}
    </WideButton>
  );
}

function Line({
  children,
  warns = false,
}: {
  readonly children: string | undefined;
  readonly warns?: boolean;
}) {
  return (
    <Reveal open={children !== undefined} inGap="$1">
      <Text fontSize="$2" color={warns ? '$warningText' : '$textMuted'} select="text">
        {children}
      </Text>
    </Reveal>
  );
}

export function DesktopVersion({ shell, state }: DesktopVersionProps) {
  const hub = useHubStatus().data?.version;
  const own = state.release ?? state.version;
  const age = compareReleases(state.release ?? undefined, hub);
  const hasNothingNewer = state.updates && state.update.step === 'nothing-newer';
  const isBehind = age === 'older' || age === 'other';
  const waitsForMac = hasNothingNewer && isBehind && state.system === 'macos';
  const different = waitsForMac ? undefined : ageText(age);
  const told = progress(state.update);
  const followsByItself = state.updates && state.system === 'macos';
  return (
    <Section label={t`Desktop app`}>
      {followsByItself ? (
        <Group>
          <DesktopSwitch
            label={t`Update by itself`}
            icon="refresh"
            value={state.updateByItself}
            change={shell.setUpdateByItself}
          />
        </Group>
      ) : null}
      {state.updates ? <UpdateButton shell={shell} state={state} /> : null}
      <VersionLines>
        <Line>{t`This app: ${own}`}</Line>
        <Line>{hub ? t`Hub: ${hub}` : undefined}</Line>
        <Line warns>{different}</Line>
        <Line warns={state.update.step === 'failed'}>{told}</Line>
        <Line>{age === 'older' && !state.updates ? cannotFollow : undefined}</Line>
        <Line>{waitsForMac ? newestForMacs : undefined}</Line>
        <Line>{age === 'older' && hasNothingNewer && !waitsForMac ? howToGet : undefined}</Line>
      </VersionLines>
    </Section>
  );
}

export function DesktopAppVersion() {
  const state = useDesktopStore((store) => store.state);
  const shell = findShell();
  return shell && state ? <DesktopVersion shell={shell} state={state} /> : null;
}
