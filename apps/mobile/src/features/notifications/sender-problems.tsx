import { ChevronRight } from '@tamagui/lucide-icons';
import { router } from 'expo-router';
import { Button, YStack } from 'tamagui';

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
  if (problems.length === 0) return null;
  return (
    <YStack>
      {problems.map(({ device, text }) => (
        <Button
          key={device.id}
          chromeless
          justify="space-between"
          px="$2"
          iconAfter={ChevronRight}
          onPress={() =>
            router.push({ pathname: '/devices/[deviceId]', params: { deviceId: device.id } })
          }
        >
          <Button.Text flex={1} fontSize="$2" color="$orange10" numberOfLines={2}>
            {`${device.displayName}: ${text}`}
          </Button.Text>
        </Button>
      ))}
    </YStack>
  );
}
