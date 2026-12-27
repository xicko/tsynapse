import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';
import { Radio } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

import { revealHidden } from '@/features/agents/text/plain-text';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { showLiveView, useLiveViews } from './live-view';

function shownBy({ running, createdAt }: Terminal, now: number): string {
  const since = clockTime(createdAt, now);
  if (!running) return t`Live: shell, since ${since}`;
  const program = revealHidden(running);
  return t`Live: ${program}, since ${since}`;
}

export function LiveViews({ deviceId }: { readonly deviceId: string }) {
  const views = useLiveViews(deviceId);
  const now = useNow();
  if (views.length === 0) return null;
  return (
    <YStack gap="$2" pt="$3" role="group" aria-label={t`Live views`}>
      {views.map((view) => (
        <Button key={view.id} height="$true" icon={Radio} onPress={() => showLiveView(view.id)}>
          <Text shrink={1} fontSize="$2" numberOfLines={1}>
            {shownBy(view, now)}
          </Text>
        </Button>
      ))}
    </YStack>
  );
}
