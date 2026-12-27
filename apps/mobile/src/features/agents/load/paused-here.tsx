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
        message="The limit is 0%. Raise it, and this one goes on."
      />
      <Button height="$true" onPress={() => router.push(loadHref)}>
        Change the limit
      </Button>
    </YStack>
  );
}
