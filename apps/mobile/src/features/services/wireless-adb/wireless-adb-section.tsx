import { CodeXml, Search } from '@tamagui/lucide-icons';
import { Button, Group, Section, showToast, SwitchRow, Text } from '@tsynapse/ui';
import type { RootState, WirelessAdb, WirelessAdbState } from 'tsynapse-native';

import { explains } from '@/explained/explained-sheet';

import { openScreen } from '../open-screen';
import { rootIsOn } from '../root/use-root';
import { Hint } from '../service-rows';
import { HubPort, useHubPort } from './hub-port';
import { OpenToEveryone } from './open-to-everyone';
import { askToLimit, askToOpen } from './root-questions';
import {
  useRootChange,
  useWirelessAdbState,
  type RootChange,
  type RootRequest,
} from './wireless-adb-state';

type RootedPhoneProps = {
  readonly wirelessAdb: WirelessAdb;
  readonly state: WirelessAdbState;
  readonly usesRoot: boolean;
};

function doneMessage({ change, port }: RootRequest): string {
  switch (change) {
    case 'askRoot':
      return 'Checked with root';
    case 'verify':
      return `ADB answers on port ${port}`;
    case 'open':
      return `Port ${port} is open to your tailnet`;
    case 'close':
      return `Port ${port} is closed`;
  }
}

function isAgreed(change: RootChange, state: WirelessAdbState): Promise<boolean> | boolean {
  const { access, port, otherModule } = state;
  if (change !== 'open') return true;
  return access === 'everywhere' ? askToLimit(port) : askToOpen(port, otherModule);
}

const whoGetsIn = ({ access, keptOpen }: WirelessAdbState): string =>
  access === 'closed' && keptOpen
    ? 'Closed now. It opens again with USB debugging and Tailscale.'
    : 'Computers of your tailnet can control this phone.';

function Hints({ state, usesRoot }: Pick<RootedPhoneProps, 'state' | 'usesRoot'>) {
  return (
    <>
      {state.otherModule ? (
        <Hint>Another module opens ADB after a restart. tsynapse leaves it alone.</Hint>
      ) : null}
      {state.access === 'everywhere' ? null : <Hint>{whoGetsIn(state)}</Hint>}
      {usesRoot ? null : <Hint>Needs root</Hint>}
    </>
  );
}

function RootedPhone({ wirelessAdb, state, usesRoot }: RootedPhoneProps) {
  const { port, access, keptOpen } = state;
  const hub = useHubPort();
  const root = useRootChange(wirelessAdb, (request) => {
    if (request.change === 'verify') hub.save(request.port);
    if (request.change === 'close' && hub.typed === request.port) hub.save(0);
    showToast({ title: doneMessage(request) });
  });

  const start = async (change: RootChange) => {
    if (await isAgreed(change, state)) root.mutate({ change, port });
  };
  const change = (next: RootChange) => void start(next);
  const isOff = root.isPending || !usesRoot;

  return (
    <Section label="Wireless ADB" onInfo={explains('adb')}>
      {access === 'everywhere' ? (
        <OpenToEveryone port={port} hub={hub} busy={isOff} onChange={change} />
      ) : (
        <Group>
          <SwitchRow
            label="Open to your tailnet"
            icon="adb"
            hint={`Port ${port}`}
            value={access === 'tailnet' || keptOpen}
            disabled={isOff}
            onChange={(on) => change(on ? 'open' : 'close')}
          />
        </Group>
      )}
      <Hints state={state} usesRoot={usesRoot} />
      <Text aria-live="polite" px="$2" fontSize="$2" color="$color">
        {root.isPending ? 'Waiting for root. Your root app may ask you.' : root.problem}
      </Text>
      {root.result === 'debugging-off' ? (
        <Button icon={CodeXml} onPress={() => openScreen(wirelessAdb.openDeveloperOptions)}>
          Developer options
        </Button>
      ) : null}
      {root.isPending ? null : <HubPort access={access} port={port} hub={hub} />}
      {usesRoot ? (
        <Button icon={Search} disabled={root.isPending} onPress={() => change('askRoot')}>
          Check with root
        </Button>
      ) : null}
    </Section>
  );
}

type WirelessAdbSectionProps = {
  readonly wirelessAdb: WirelessAdb;
  readonly root: RootState | null;
};

export function WirelessAdbSection({ wirelessAdb, root }: WirelessAdbSectionProps) {
  const { data: state } = useWirelessAdbState(wirelessAdb);
  if (!state) return null;
  return <RootedPhone wirelessAdb={wirelessAdb} state={state} usesRoot={rootIsOn(root)} />;
}
