import type { Device, TestPhone } from '@tsynapse/api';
import { confirm, Group, Reveal, SwitchRow } from '@tsynapse/ui';

import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { sentence } from '@/features/nodes/capabilities';
import { ownerAgrees } from '@/lock/authenticate';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useAllowTestPhone, useTestPhone, useTestPhones } from './test-phone-queries';

const consequences =
  'Agents then see everything on its screen, also notifications. They can tap, type and open every app there, also apps with your accounts. Choose a phone that is only for tests. tsynapse installs a small helper on it that reads the screen.';

async function agrees(name: string): Promise<boolean> {
  const agreed = await confirm({
    title: `Let agents use ${name}?`,
    message: consequences,
    confirmLabel: 'Allow',
  });
  return agreed && (await ownerAgrees(`Let agents use ${name}`));
}

function hintOf(phone: TestPhone | undefined, refusal: string | undefined, now: number): string {
  if (phone) return `Allowed by ${phone.allowedBy}, ${timeAgo(phone.allowedAt, now)}`;
  return refusal
    ? sentence(refusal)
    : 'An agent can then try an app on it, look at the screen, tap and type';
}

export function TestPhoneSwitch({ device }: { readonly device: Device }) {
  const { data } = useTestPhones();
  const phone = useTestPhone(device.id);
  const { mutate, isPending } = useAllowTestPhone(device.id);
  const now = useNow();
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
      <Group>
        <SwitchRow
          label="For tests by agents"
          hint={hintOf(phone, data?.refusal, now)}
          value={phone !== undefined}
          saving={isPending}
          disabled={phone === undefined && Boolean(data?.refusal)}
          onChange={(allowed) => void change(allowed)}
        />
      </Group>
    </Reveal>
  );
}
