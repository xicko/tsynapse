import { Button } from '@tsynapse/ui';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { Notice } from '@/components/notice';

import { loadHref } from '../agent-routes';

export function PausedHere({ computer }: { readonly computer: string }) {
  return (
    <YStack gap="$2">
      <Notice
        title={`Agents on ${computer} are paused`}
        message="The limit there is 0%. This one goes on where it was when you raise it. What you send meanwhile waits."
      />
      <Button height={44} onPress={() => router.push(loadHref)}>
        Change the limit
      </Button>
    </YStack>
  );
}
