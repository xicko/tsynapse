import { t } from '@lingui/core/macro';
import type { Device, NotificationSender } from '@tsynapse/api';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { PageColumn } from '@/components/page-column';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { senderProblem } from './sender-text';
import { useNotificationSenders } from './senders-queries';

const hiddenCodes = ({ codesHidden }: NotificationSender, { current }: Device) =>
  codesHidden && !current ? t`Android hides its one-time codes` : undefined;

export function SenderProblems() {
  const now = useNow();
  const senders = useNotificationSenders();
  const { devices } = useTailnetDevices();
  const problems = senders.flatMap((sender) => {
    const device = devices.find(({ id }) => id === sender.deviceId);
    if (!device) return [];
    const text = senderProblem(sender, device.online, now) ?? hiddenCodes(sender, device);
    return text ? [{ device, text }] : [];
  });
  return (
    <Reveal open={problems.length > 0} keeps="bottom" inGap="$2">
      <PageColumn kind="list" pb="$2">
        <Group>
          {problems.map(({ device, text }) => (
            <Row
              key={device.id}
              icon="quiet"
              title={device.displayName}
              detail={text}
              onPress={() =>
                router.push({
                  pathname: '/devices/[deviceId]',
                  params: { deviceId: device.id, tab: 'facts' },
                })
              }
            />
          ))}
        </Group>
      </PageColumn>
    </Reveal>
  );
}
