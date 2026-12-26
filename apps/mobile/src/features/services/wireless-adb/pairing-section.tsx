import { Link2 } from '@tamagui/lucide-icons';
import { Button, Section, showToast } from '@tsynapse/ui';
import type { BackgroundServices, PairingStart, PhonePairing, WirelessAdb } from 'tsynapse-native';

import { Hint } from '../service-rows';
import { useWirelessAdbState } from './wireless-adb-state';

const problems: Readonly<Partial<Record<PairingStart, { title: string; message: string }>>> = {
  'no-notifications': {
    title: 'Notifications are off',
    message: 'The 6 digits go into a notification about devices. Allow it, then press again.',
  },
  'no-settings': {
    title: 'The settings could not be opened',
    message: 'Open the Developer options, then Wireless debugging. The notification waits there.',
  },
};

type PairingSectionProps = {
  readonly pairing: PhonePairing;
  readonly services: BackgroundServices;
  readonly wirelessAdb: WirelessAdb;
};

export function PairingSection({ pairing, services, wirelessAdb }: PairingSectionProps) {
  const { data: rootPort } = useWirelessAdbState(wirelessAdb);
  const isOpenThroughRoot = rootPort && (rootPort.access !== 'closed' || rootPort.keptOpen);
  if (rootPort === undefined || isOpenThroughRoot || !pairing.isSupported()) return null;

  const start = async () => {
    let started = pairing.start();
    if (started === 'no-notifications') {
      await services.allowNotifications();
      started = pairing.start();
    }
    const problem = problems[started];
    if (problem) showToast({ ...problem, tone: 'error' });
  };

  return (
    <Section label="Wireless debugging">
      <Button icon={Link2} onPress={() => void start()}>
        Pair a computer
      </Button>
      <Hint>
        One of your computers can control this phone then, without a cable. Android shows a code,
        and you type its 6 digits into a notification of tsynapse.
      </Hint>
      <Hint>
        When Android opens the page about the phone instead, press Build number there 7 times. This
        brings the Developer options.
      </Hint>
    </Section>
  );
}
