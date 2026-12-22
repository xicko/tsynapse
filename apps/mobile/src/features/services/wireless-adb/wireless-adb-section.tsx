import { CodeXml, Lock, X } from '@tamagui/lucide-icons';
import { Section, showToast } from '@tsynapse/ui';
import { Button, Text, YGroup, YStack } from 'tamagui';
import type { WirelessAdb, WirelessAdbState } from 'tsynapse-native';

import { openScreen } from '../open-screen';
import { Hint, SwitchRow } from '../service-rows';
import { HubPort, useHubPort } from './hub-port';
import { askToKeep, askToOpen } from './root-questions';
import { useRootChange, useWirelessAdbState, type RootChange } from './wireless-adb-state';

type RootedPhoneProps = {
  readonly wirelessAdb: WirelessAdb;
  readonly state: WirelessAdbState;
};

type RootRowProps = {
  readonly state: WirelessAdbState;
  readonly busy: boolean;
  readonly onChange: (change: RootChange) => void;
};

function doneMessage(change: RootChange, port: number): string {
  switch (change) {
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

function OpenToEveryone({ state: { port }, busy, onChange }: RootRowProps) {
  return (
    <YStack role="alert" gap="$2" p="$3" rounded="$4" borderWidth={1} borderColor="$red8">
      <Text fontWeight="600" color="$red10">{`Port ${port} is open to every network`}</Text>
      <Text fontSize="$2" color="$color11">
        Another app opened it, or Android dropped the limit. Every network this phone joins and
        every app on it can reach ADB.
      </Text>
      <Button icon={Lock} disabled={busy} onPress={() => onChange('open')}>
        Limit it to your tailnet
      </Button>
      <Button icon={X} disabled={busy} onPress={() => onChange('close')}>
        Close the port
      </Button>
    </YStack>
  );
}

function PortRows({ state, busy, onChange }: RootRowProps) {
  const { access, afterRestart, port } = state;
  const isKept = afterRestart === 'on' || afterRestart === 'outdated';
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
      {isKept || (access === 'tailnet' && afterRestart === 'off') ? (
        <SwitchRow
          label="Open it again after a restart"
          on={isKept}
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
          The Magisk module wireless-adb is installed too. After a restart it opens its port to
          every network. Turn it off in Magisk.
        </Hint>
      ) : null}
    </>
  );
}

function explain({ access, afterRestart }: WirelessAdbState): string {
  if (access === 'closed') {
    return 'Lets the computers of your tailnet control this phone with ADB. It needs root and USB debugging.';
  }
  const newComputers = 'A new computer has to be allowed on the screen of this phone.';
  return afterRestart === 'on' || afterRestart === 'outdated'
    ? newComputers
    : `${newComputers} The port closes when the phone restarts.`;
}

function RootedPhone({ wirelessAdb, state }: RootedPhoneProps) {
  const { port, access } = state;
  const hub = useHubPort();
  const root = useRootChange(wirelessAdb, (change) => {
    if (change === 'open') hub.save(port);
    if (change === 'close' && hub.port === port) hub.save(0);
    showToast({ title: doneMessage(change, port) });
  });

  const start = async (change: RootChange) => {
    if (change === 'open' && !(await askToOpen(port))) return;
    if (change === 'keepAfterRestart' && !(await askToKeep(port))) return;
    root.mutate(change);
  };
  const row = { state, busy: root.isPending, onChange: (change: RootChange) => void start(change) };

  return (
    <Section label="Wireless ADB">
      {access === 'everywhere' ? <OpenToEveryone {...row} /> : null}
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
    </Section>
  );
}

export function WirelessAdbSection({ wirelessAdb }: { readonly wirelessAdb: WirelessAdb }) {
  const { data: state } = useWirelessAdbState(wirelessAdb);
  return state ? <RootedPhone wirelessAdb={wirelessAdb} state={state} /> : null;
}
