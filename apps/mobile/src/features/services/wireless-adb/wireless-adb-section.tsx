import { CodeXml, Search } from '@tamagui/lucide-icons';
import { Button, Group, Section, showToast, SwitchRow } from '@tsynapse/ui';
import { Text } from 'tamagui';
import type { RootState, WirelessAdb, WirelessAdbState } from 'tsynapse-native';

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

function explain({ access, afterRestart, otherModule, keptOpen }: WirelessAdbState): string {
  if (access === 'closed') {
    return keptOpen
      ? 'The port is closed at the moment. tsynapse opens it again by itself, as long as USB debugging and Tailscale are on.'
      : 'Lets the computers of your tailnet control this phone with ADB. It needs root and USB debugging.';
  }
  const newComputers = 'A new computer has to be allowed on the screen of this phone.';
  if (!keptOpen) return newComputers;
  if (afterRestart === 'on') {
    return `${newComputers} After a restart the port opens before you unlock the phone.`;
  }
  return otherModule || afterRestart === 'unknown'
    ? newComputers
    : `${newComputers} After a restart the port opens once the phone is unlocked.`;
}

function Hints({ state, usesRoot }: Pick<RootedPhoneProps, 'state' | 'usesRoot'>) {
  return (
    <>
      {state.otherModule ? (
        <Hint>
          Another module on this phone opens ADB after every restart, with its own rules. tsynapse
          does not change it.
        </Hint>
      ) : null}
      {state.access === 'everywhere' ? null : <Hint>{explain(state)}</Hint>}
      {usesRoot ? null : <Hint>Turn on Use root above to change this.</Hint>}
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
    <Section label="Wireless ADB">
      {access === 'everywhere' ? (
        <OpenToEveryone port={port} hub={hub} busy={isOff} onChange={change} />
      ) : (
        <Group>
          <SwitchRow
            label={`Open port ${port} to your tailnet`}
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
