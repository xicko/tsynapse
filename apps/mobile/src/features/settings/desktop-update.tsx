import { Download, RefreshCw } from '@tamagui/lucide-icons';
import { Button, Section } from '@tsynapse/ui';
import { Text } from 'tamagui';

import type { DesktopShell, DesktopState, DesktopUpdate } from '@/desktop/desktop-shell';
import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { ageText, compareReleases } from '@/releases/compare-releases';

import { DesktopSwitch } from './desktop-switch';
import { useDesktopAction } from './use-desktop-action';

type DesktopVersionProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

const howToGet =
  'The hub has no newer app for this computer. Its release needs one for this system: run “pnpm release --desktop” on such a computer, or install the new app as you installed this one.';
const newestForMacs =
  'This is the newest app for a Mac that the hub has. Only a Mac can build it, so it may come later than the rest of a release. It works with this hub, and the next one arrives by itself.';
const cannotFollow =
  'This copy was built without the key for updates, so it cannot take the app of the hub. Install an app that “pnpm release --desktop” built once, and it follows from then on.';

function progress(update: DesktopUpdate): string | undefined {
  switch (update.step) {
    case 'unknown':
    case 'nothing-newer':
      return undefined;
    case 'hub-away':
      return `No look for a new version: ${update.reason}.`;
    case 'on-hub':
      return `Version ${update.release} is on the hub.`;
    case 'put-off':
      return `Version ${update.release} waits, because you chose later. The app asks again tomorrow.`;
    case 'downloading':
      return `Version ${update.release} is downloading, ${update.percent}%.`;
    case 'ready':
      return `Version ${update.release} is ready and waits: ${update.reason}.`;
    case 'installing':
      return `Version ${update.release} is being installed. The app starts again.`;
    case 'failed':
      return `Version ${update.release} was not installed: ${update.reason}.`;
  }
}

const canBeInstalled = ({ step }: DesktopUpdate) =>
  step === 'on-hub' || step === 'put-off' || step === 'ready' || step === 'failed';

const isBusy = ({ step }: DesktopUpdate) => step === 'downloading' || step === 'installing';

function UpdateButton({ shell, state }: DesktopVersionProps) {
  const { busy, run } = useDesktopAction('Updates');
  if (isBusy(state.update)) return null;
  const installs = canBeInstalled(state.update);
  return (
    <Button
      justify="flex-start"
      icon={installs ? Download : RefreshCw}
      disabled={busy}
      onPress={() => run(installs ? shell.installUpdate : shell.checkForUpdate)}
    >
      {installs ? 'Install and start again' : 'Look for an update'}
    </Button>
  );
}

function Line({
  children,
  warns = false,
}: {
  readonly children: string;
  readonly warns?: boolean;
}) {
  return (
    <Text fontSize="$2" color={warns ? '$warningText' : '$textMuted'} select="text">
      {children}
    </Text>
  );
}

export function DesktopVersion({ shell, state }: DesktopVersionProps) {
  const hub = useHubStatus().data?.version;
  const age = compareReleases(state.release ?? undefined, hub);
  const hasNothingNewer = state.updates && state.update.step === 'nothing-newer';
  const isBehind = age === 'older' || age === 'other';
  const waitsForMac = hasNothingNewer && isBehind && state.system === 'macos';
  const different = waitsForMac ? undefined : ageText(age);
  const told = progress(state.update);
  const followsByItself = state.updates && state.system === 'macos';
  return (
    <Section label="Desktop app">
      {followsByItself ? (
        <DesktopSwitch
          label="Update by itself"
          note="Takes the app of the hub while the window is closed and nothing runs here."
          value={state.updateByItself}
          change={shell.setUpdateByItself}
        />
      ) : null}
      {state.updates ? <UpdateButton shell={shell} state={state} /> : null}
      <Line>{`This app: ${state.release ?? state.version}`}</Line>
      {hub ? <Line>{`Hub: ${hub}`}</Line> : null}
      {different ? <Line warns>{different}</Line> : null}
      {told ? <Line warns={state.update.step === 'failed'}>{told}</Line> : null}
      {age === 'older' && !state.updates ? <Line>{cannotFollow}</Line> : null}
      {waitsForMac ? <Line>{newestForMacs}</Line> : null}
      {age === 'older' && hasNothingNewer && !waitsForMac ? <Line>{howToGet}</Line> : null}
    </Section>
  );
}
