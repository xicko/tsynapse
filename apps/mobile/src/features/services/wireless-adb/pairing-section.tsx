import { t } from '@lingui/core/macro';
import { Link2 } from '@tamagui/lucide-icons';
import { Button, Section, showToast } from '@tsynapse/ui';
import type {
  BackgroundServices,
  ComputerToPair,
  PairingStart,
  PhonePairing,
  WirelessAdb,
} from 'tsynapse-native';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { PairingComputer, usePairingChoice } from '@/features/remote/pairing-computer';

import { useWirelessAdbState } from './wireless-adb-state';

const problems: Readonly<Partial<Record<PairingStart, { title: string; message: string }>>> = {
  'no-notifications': {
    title: t`Notifications are off`,
    message: t`You type the code into one. Allow them, then press again.`,
  },
  'no-settings': {
    title: t`Could not open the settings`,
    message: t`Open Developer options, then Wireless debugging. The notification waits.`,
  },
};

type PairingFormProps = {
  readonly deviceId: string;
  readonly pairing: PhonePairing;
  readonly services: BackgroundServices;
};

function PairingForm({ deviceId, pairing, services }: PairingFormProps) {
  const choice = usePairingChoice(deviceId);
  const { computer } = choice;

  const start = async (named: ComputerToPair) => {
    let started = pairing.start(named);
    if (started === 'no-notifications') {
      await services.allowNotifications();
      started = pairing.start(named);
    }
    const problem = problems[started];
    if (problem) showToast({ ...problem, tone: 'error' });
  };

  return (
    <Section label={t`Wireless debugging`}>
      <PairingComputer choice={choice} />
      <Button
        icon={Link2}
        disabled={!computer}
        onPress={computer ? () => void start(computer) : undefined}
      >
        {t`Pair a computer`}
      </Button>
    </Section>
  );
}

type PairingSectionProps = Omit<PairingFormProps, 'deviceId'> & {
  readonly wirelessAdb: WirelessAdb;
};

export function PairingSection({ pairing, services, wirelessAdb }: PairingSectionProps) {
  const { current } = useTailnetDevices();
  const { data: rootPort } = useWirelessAdbState(wirelessAdb);
  const isOpenThroughRoot = rootPort && (rootPort.access !== 'closed' || rootPort.keptOpen);
  if (!current || rootPort === undefined || isOpenThroughRoot || !pairing.isSupported())
    return null;
  return <PairingForm deviceId={current.id} pairing={pairing} services={services} />;
}
