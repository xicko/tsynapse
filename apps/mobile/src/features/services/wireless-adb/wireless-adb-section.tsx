import { t } from '@lingui/core/macro';
import { CodeXml, Search } from '@tamagui/lucide-icons';
import { Button, Group, Reveal, Section, showToast, SwitchRow, Text } from '@tsynapse/ui';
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
      return t`Checked with root`;
    case 'verify':
      return t`ADB answers on port ${port}`;
    case 'open':
      return t`Port ${port} is open to your tailnet`;
    case 'close':
      return t`Port ${port} is closed`;
  }
}

function isAgreed(change: RootChange, state: WirelessAdbState): Promise<boolean> | boolean {
  const { access, port, otherModule } = state;
  if (change !== 'open') return true;
  return access === 'everywhere' ? askToLimit(port) : askToOpen(port, otherModule);
}

const whoGetsIn = ({ access, keptOpen }: WirelessAdbState): string =>
  access === 'closed' && keptOpen
    ? t`Closed now. It opens again with USB debugging and Tailscale.`
    : t`Computers of your tailnet can control this phone.`;

function Hints({ state, usesRoot }: Pick<RootedPhoneProps, 'state' | 'usesRoot'>) {
  return (
    <>
      {state.otherModule ? (
        <Hint>{t`Another module opens ADB. tsynapse leaves it alone.`}</Hint>
      ) : null}
      {state.access === 'everywhere' ? null : <Hint>{whoGetsIn(state)}</Hint>}
      {usesRoot ? null : <Hint>{t`Needs root`}</Hint>}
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
  const note = root.isPending ? t`Waiting for root. Your root app may ask you.` : root.problem;

  return (
    <Section label={t`Wireless ADB`} onInfo={explains('adb')}>
      {access === 'everywhere' ? (
        <OpenToEveryone port={port} hub={hub} busy={isOff} onChange={change} />
      ) : (
        <Group>
          <SwitchRow
            label={t`Open to your tailnet`}
            icon="adb"
            hint={t`Port ${port}`}
            value={access === 'tailnet' || keptOpen}
            disabled={isOff}
            onChange={(on) => change(on ? 'open' : 'close')}
          />
        </Group>
      )}
      <Hints state={state} usesRoot={usesRoot} />
      <Reveal open={note !== undefined} inGap="$2">
        <Text role="status" px="$2" fontSize="$2" color="$color">
          {note}
        </Text>
      </Reveal>
      <Reveal open={root.result === 'debugging-off'} inGap="$2">
        <Button
          look="outline"
          icon={CodeXml}
          onPress={() => openScreen(wirelessAdb.openDeveloperOptions)}
        >
          {t`Developer options`}
        </Button>
      </Reveal>
      <HubPort access={access} port={port} hub={hub} busy={root.isPending} />
      {usesRoot ? (
        <Button
          look="outline"
          icon={Search}
          disabled={root.isPending}
          onPress={() => change('askRoot')}
        >
          {t`Check with root`}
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
