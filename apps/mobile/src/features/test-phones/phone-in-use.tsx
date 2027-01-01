import { t } from '@lingui/core/macro';
import type { AgentSession, Device, PhoneUse, TestPhone } from '@tsynapse/api';
import { Smartphone } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { ArrowUpRight, Eye } from '@tamagui/lucide-icons';
import { View } from 'tamagui';

import { QuietButton } from '@/components/quiet-button';
import { ActionLine } from '@/components/action-line';
import { columnWidths } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import type { Glance } from '@/features/agents/glances/glance';
import { openSession } from '@/features/agents/open-agent';
import { useDevices } from '@/features/devices/devices-queries';
import { openScreen } from '@/features/remote/open-shell';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import {
  useAllowTestPhone,
  usePhoneOf,
  useSimulatedPhoneOf,
  useStopSimulatedPhone,
  useTakeBackTestPhone,
  useTestPhone,
} from './test-phone-queries';

type StopProps = { readonly deviceId: string; readonly label: string };

function StopUse({ deviceId, label }: StopProps) {
  const { mutate, isPending } = useTakeBackTestPhone(deviceId);
  return (
    <Button height="$true" px="$3" busy={isPending} aria-label={label} onPress={() => mutate()}>
      {t`Stop`}
    </Button>
  );
}

const stopOn = (name: string) => t`Stop the agent on ${name}`;

type UsedPhoneProps = {
  readonly use: NonNullable<TestPhone['use']>;
  readonly device: Device;
  readonly now: number;
};

function UsedPhone({ use, device, now }: UsedPhoneProps) {
  const since = clockTime(use.since, now);
  const title = revealHidden(use.title);
  return (
    <ActionLine title={t`An agent uses this phone`} detail={t`Since ${since}: ${title}`}>
      <QuietButton icon={ArrowUpRight} onPress={() => openSession(use.sessionId)}>
        {t`Session`}
      </QuietButton>
      <StopUse deviceId={device.id} label={stopOn(device.displayName)} />
    </ActionLine>
  );
}

type RestingPhoneProps = {
  readonly until: string;
  readonly deviceId: string;
  readonly now: number;
};

function RestingPhone({ until, deviceId, now }: RestingPhoneProps) {
  const { mutate, isPending } = useAllowTestPhone(deviceId);
  const time = clockTime(until, now);
  return (
    <ActionLine title={t`Taken back from the agents`} detail={t`They can use it again at ${time}`}>
      <Button look="outline" height="$true" px="$3" busy={isPending} onPress={() => mutate(true)}>
        {t`Allow it now`}
      </Button>
    </ActionLine>
  );
}

export function AgentOnPhone({ device }: { readonly device: Device }) {
  const { use, restsUntil } = useTestPhone(device.id) ?? {};
  const now = useNow();
  const until = restsUntil && Date.parse(restsUntil) > now ? restsUntil : undefined;
  return (
    <Reveal open={use !== undefined || until !== undefined} appears follows>
      <View px="$3" py="$2" borderBottomWidth="$line.hairline" borderBottomColor="$borderColor">
        <View width="100%" maxW={columnWidths.controls} self="center">
          {use ? <UsedPhone use={use} device={device} now={now} /> : null}
          {until && !use ? <RestingPhone until={until} deviceId={device.id} now={now} /> : null}
        </View>
      </View>
    </Reveal>
  );
}

function useNameOfPhone(deviceId: string | undefined): string | undefined {
  return useDevices().data?.find(({ id }) => id === deviceId)?.displayName;
}

function RealPhone({ phone }: { readonly phone: TestPhone }) {
  const name = useNameOfPhone(phone.deviceId);
  return (
    <ActionLine title={name ? t`Uses ${name}` : t`Uses a phone`}>
      <QuietButton
        icon={Eye}
        aria-label={name ? t`See the screen of ${name}` : t`See the screen of the phone`}
        onPress={() => openScreen(phone.deviceId)}
      >
        {t`Watch`}
      </QuietButton>
      <StopUse
        deviceId={phone.deviceId}
        label={name ? stopOn(name) : t`Stop the agent on the phone`}
      />
    </ActionLine>
  );
}

function SimulatedPhone({ use }: { readonly use: PhoneUse }) {
  const { mutate, isPending } = useStopSimulatedPhone(use.sessionId);
  const computer = useDevices().data?.find(({ id }) => id === use.nodeId)?.displayName;
  return (
    <ActionLine
      title={t`Uses a simulated phone`}
      detail={
        computer
          ? t`It runs on ${computer}, only for this session`
          : t`It runs on its computer, only for this session`
      }
    >
      <Button
        height="$true"
        px="$3"
        busy={isPending}
        aria-label={t`Stop the simulated phone`}
        onPress={() => mutate()}
      >
        {t`Stop`}
      </Button>
    </ActionLine>
  );
}

function PhoneOfSession({ session }: { readonly session: AgentSession }) {
  const phone = usePhoneOf(session);
  const simulated = useSimulatedPhoneOf(session);
  if (!phone && !simulated) return null;
  return (
    <View py="$1.5" px="$3" rounded="$4" borderWidth="$line.hairline" borderColor="$borderColor">
      {phone ? <RealPhone phone={phone} /> : null}
      {simulated && !phone ? <SimulatedPhone use={simulated} /> : null}
    </View>
  );
}

export function usePhoneGlance(session: AgentSession): Glance | undefined {
  const phone = usePhoneOf(session);
  const simulated = useSimulatedPhoneOf(session);
  const name = useNameOfPhone(phone?.deviceId);
  if (!phone && !simulated) return undefined;
  const real = name ? t`${name} in use` : t`Phone in use`;
  return {
    name: 'phone',
    icon: Smartphone,
    words: phone ? real : t`Simulated phone in use`,
    opened: <PhoneOfSession session={session} />,
  };
}
