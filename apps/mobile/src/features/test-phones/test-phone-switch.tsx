import type { Device, TestPhone } from '@tsynapse/api';
import { confirm, FieldNote, Group, Reveal, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { sentence } from '@/features/nodes/capabilities';
import { ownerAgrees } from '@/lock/authenticate';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useAllowTestPhone, useTestPhone, useTestPhones } from './test-phone-queries';

const consequences =
  'Agents then see everything on its screen, also notifications. They can install the apps that they build, and tap, type and open every app there, also apps with your accounts. In tsynapse on that phone they could answer other agents in your place. Choose a phone that is only for tests. tsynapse installs a small helper on it that reads the screen.';

async function agrees(name: string): Promise<boolean> {
  const agreed = await confirm({
    title: `Let agents use ${name}?`,
    message: consequences,
    confirmLabel: 'Allow',
  });
  return agreed && (await ownerAgrees(`Let agents use ${name}`));
}

function hintOf(phone: TestPhone | undefined, now: number): string {
  return phone
    ? `Allowed by ${phone.allowedBy}, ${timeAgo(phone.allowedAt, now)}`
    : 'An agent can then install an app that it builds, look at the screen, tap and type';
}

export function TestPhoneSwitch({ device }: { readonly device: Device }) {
  const { data } = useTestPhones();
  const phone = useTestPhone(device.id);
  const { mutate, isPending } = useAllowTestPhone(device.id);
  const now = useNow();
  const refusal = phone ? undefined : data?.refusal;
  const isReachable = isAndroid(device) && adbAddress(device) !== undefined;
  const change = async (allowed: boolean) => {
    if (!allowed || (await agrees(device.displayName))) mutate(allowed);
  };
  return (
    <Reveal
      open={data !== undefined && (isReachable || phone !== undefined)}
      appears
      follows
      inGap="$3"
    >
      <YStack gap="$2">
        <Group>
          <SwitchRow
            label="For tests by agents"
            hint={hintOf(phone, now)}
            value={phone !== undefined}
            saving={isPending}
            disabled={Boolean(refusal)}
            onChange={(allowed) => void change(allowed)}
          />
        </Group>
        <FieldNote hint={refusal && sentence(refusal)} />
      </YStack>
    </Reveal>
  );
}
