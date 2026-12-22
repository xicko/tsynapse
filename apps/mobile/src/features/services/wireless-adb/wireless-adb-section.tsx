import { CodeXml, Search } from '@tamagui/lucide-icons';
import { Section, showToast } from '@tsynapse/ui';
import { Button, Text, YGroup } from 'tamagui';
import type { WirelessAdb, WirelessAdbState } from 'tsynapse-native';

import { openScreen } from '../open-screen';
import { Hint, SwitchRow } from '../service-rows';
import { HubPort, useHubPort } from './hub-port';
import { OpenToEveryone } from './open-to-everyone';
import { askToKeep, askToLimit, askToOpen } from './root-questions';
import {
  useRootChange,
  useWirelessAdbState,
  type RootChange,
  type RootRequest,
} from './wireless-adb-state';

type RootedPhoneProps = {
  readonly wirelessAdb: WirelessAdb;
  readonly state: WirelessAdbState;
};

type RootRowProps = {
  readonly state: WirelessAdbState;
  readonly busy: boolean;
  readonly onChange: (change: RootChange) => void;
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
    case 'keepAfterRestart':
      return 'The port opens after every restart';
    case 'forgetAfterRestart':
      return 'The port stays closed after a restart';
  }
}

function isKept({ afterRestart }: WirelessAdbState): boolean {
  return afterRestart === 'on' || afterRestart === 'outdated';
}

function canBeKept({ access, afterRestart, otherModule }: WirelessAdbState): boolean {
  return access === 'tailnet' && afterRestart === 'off' && !otherModule;
}

function isAgreed(change: RootChange, state: WirelessAdbState): Promise<boolean> | boolean {
  const { access, port } = state;
  if (change === 'keepAfterRestart') return askToKeep(port);
  if (change !== 'open') return true;
  return access === 'everywhere' ? askToLimit(port, isKept(state)) : askToOpen(port);
}

function PortRows({ state, busy, onChange }: RootRowProps) {
  const { access, port } = state;
  return (
    <YGroup gap="$0.5">
      {access === 'everywhere' ? null : (
        <SwitchRow
          label={`Open port ${port} to your tailnet`}
          on={access === 'tailnet'}
          disabled={busy}
          onChange={(on) => onChange(on ? 'open' : 'close')}
        />
      )}
      {isKept(state) || canBeKept(state) ? (
        <SwitchRow
          label="Open it again after a restart"
          on={isKept(state)}
          disabled={busy}
          onChange={(on) => onChange(on ? 'keepAfterRestart' : 'forgetAfterRestart')}
        />
      ) : null}
    </YGroup>
  );
}

function ModuleHints({ afterRestart, otherModule }: WirelessAdbState) {
  return (
    <>
      {afterRestart === 'outdated' ? (
        <Hint>
          The installed Magisk module comes from another version of this app. Turn the switch off
          and on to replace it.
        </Hint>
      ) : null}
      {otherModule ? (
        <Hint>
          Another module on this phone opens ADB after every restart, with its own rules. tsynapse
          does not change it.
        </Hint>
      ) : null}
    </>
  );
}

function CheckWithRoot({ state, busy, onChange }: RootRowProps) {
  return (
    <>
      {state.afterRestart === 'unknown' ? (
        <Hint>
          Only root knows whether something opens ADB after a restart, and on which port. Checking
          changes nothing.
        </Hint>
      ) : null}
      <Button icon={Search} disabled={busy} onPress={() => onChange('askRoot')}>
        Check with root
      </Button>
    </>
  );
}

function explain(state: WirelessAdbState): string {
  const { access, afterRestart, otherModule } = state;
  if (access === 'closed') {
    return 'Lets the computers of your tailnet control this phone with ADB. It needs root and USB debugging.';
  }
  const newComputers = 'A new computer has to be allowed on the screen of this phone.';
  return isKept(state) || afterRestart === 'unknown' || otherModule
    ? newComputers
    : `${newComputers} The port closes when the phone restarts.`;
}

function RootedPhone({ wirelessAdb, state }: RootedPhoneProps) {
  const { port, access } = state;
  const hub = useHubPort();
  const root = useRootChange(wirelessAdb, (request) => {
    if (request.change === 'open' || request.change === 'verify') hub.save(request.port);
    if (request.change === 'close' && hub.port === request.port) hub.save(0);
    showToast({ title: doneMessage(request) });
  });

  const start = async (change: RootChange) => {
    if (await isAgreed(change, state)) root.mutate({ change, port });
  };
  const row = { state, busy: root.isPending, onChange: (change: RootChange) => void start(change) };

  return (
    <Section label="Wireless ADB">
      {access === 'everywhere' ? (
        <OpenToEveryone port={port} hub={hub} busy={row.busy} onChange={row.onChange} />
      ) : null}
      <PortRows {...row} />
      <ModuleHints {...state} />
      {access === 'everywhere' ? null : <Hint>{explain(state)}</Hint>}
      <Text aria-live="polite" px="$2" fontSize="$2" color="$color11">
        {root.isPending ? 'Waiting for root. Your root app may ask you.' : root.problem}
      </Text>
      {root.result === 'debugging-off' ? (
        <Button icon={CodeXml} onPress={() => openScreen(wirelessAdb.openDeveloperOptions)}>
          Developer options
        </Button>
      ) : null}
      {root.isPending ? null : <HubPort access={access} port={port} hub={hub} />}
      <CheckWithRoot {...row} />
    </Section>
  );
}

export function WirelessAdbSection({ wirelessAdb }: { readonly wirelessAdb: WirelessAdb }) {
  const { data: state } = useWirelessAdbState(wirelessAdb);
  return state ? <RootedPhone wirelessAdb={wirelessAdb} state={state} /> : null;
}
