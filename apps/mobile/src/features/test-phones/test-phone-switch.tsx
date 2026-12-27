import { t } from '@lingui/core/macro';
import type { Device, TestPhone } from '@tsynapse/api';
import { confirm, FieldNote, Group, Reveal, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { sentence } from '@/features/nodes/capabilities';
import { ownerAgrees } from '@/lock/authenticate';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useAllowTestPhone, useTestPhone, useTestPhones } from './test-phone-queries';

const consequences = t`Agents see its screen with all notifications and can use every app, also tsynapse and those with your accounts.`;

async function agrees(name: string): Promise<boolean> {
  const agreed = await confirm({
    title: t`Let agents use ${name}?`,
    message: consequences,
    confirmLabel: t`Allow`,
    icon: 'agree',
    because: 'access',
  });
  return agreed && (await ownerAgrees(t`Let agents use ${name}`));
}

function hintOf(phone: TestPhone | undefined, now: number): string | undefined {
  if (!phone) return undefined;
  const { allowedBy: device } = phone;
  const ago = timeAgo(phone.allowedAt, now);
  return t`Allowed by ${device}, ${ago}`;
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
            label={t`For tests by agents`}
            icon="tests"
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
