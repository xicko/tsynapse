import { Link2 } from '@tamagui/lucide-icons';
import { Button, Section, showToast } from '@tsynapse/ui';
import type { BackgroundServices, PairingStart, PhonePairing, WirelessAdb } from 'tsynapse-native';

import { Hint } from '../service-rows';
import { useWirelessAdbState } from './wireless-adb-state';

const problems: Readonly<Partial<Record<PairingStart, { title: string; message: string }>>> = {
  'no-notifications': {
    title: 'Notifications are off',
    message: 'You type the code into one. Allow them, then press again.',
  },
  'no-settings': {
    title: 'The settings could not be opened',
    message: 'Open Developer options, then Wireless debugging. The notification waits.',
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
        Lets one of your computers control this phone without a cable. You type a code from Android
        into a notification.
      </Hint>
      <Hint>If Android opens the page about the phone, press Build number 7 times first.</Hint>
    </Section>
  );
}
