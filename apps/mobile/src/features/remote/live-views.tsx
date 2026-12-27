import { Button, Text } from '@tsynapse/ui';
import { Radio } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

import { revealHidden } from '@/features/agents/text/plain-text';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { showLiveView, useLiveViews } from './live-view';

export function LiveViews({ deviceId }: { readonly deviceId: string }) {
  const views = useLiveViews(deviceId);
  const now = useNow();
  if (views.length === 0) return null;
  return (
    <YStack gap="$2" pt="$3" role="group" aria-label="Live views">
      {views.map(({ id, running, createdAt }) => (
        <Button key={id} height="$true" icon={Radio} onPress={() => showLiveView(id)}>
          <Text shrink={1} fontSize="$2" numberOfLines={1}>
            {`Live: ${running ? revealHidden(running) : 'shell'}, since ${clockTime(createdAt, now)}`}
          </Text>
        </Button>
      ))}
    </YStack>
  );
}
