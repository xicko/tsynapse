import { BellOff } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { PageColumn } from '@/components/page-column';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { senderProblem } from './sender-text';
import { useNotificationSenders } from './senders-queries';

export function SenderProblems({ now }: { readonly now: number }) {
  const senders = useNotificationSenders();
  const { devices } = useTailnetDevices();
  const problems = senders.flatMap((sender) => {
    const device = devices.find(({ id }) => id === sender.deviceId);
    const text = device && senderProblem(sender, device.online, now);
    return text ? [{ device, text }] : [];
  });
  return (
    <Reveal open={problems.length > 0} keeps="bottom" inGap="$2">
      <PageColumn kind="list" pb="$2">
        <Group>
          {problems.map(({ device, text }) => (
            <Row
              key={device.id}
              icon={BellOff}
              title={device.displayName}
              detail={text}
              onPress={() =>
                router.push({ pathname: '/devices/[deviceId]', params: { deviceId: device.id } })
              }
            />
          ))}
        </Group>
      </PageColumn>
    </Reveal>
  );
}
