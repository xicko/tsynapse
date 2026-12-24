import { Button } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Notice } from '../notice';

import type { Asker } from './use-asker';

export function AskerNotices({ asker }: { readonly asker: Asker }) {
  if (asker.isAway) {
    return (
      <Notice
        title={`${asker.name} is not connected`}
        message="The agent waits for it to be back."
      />
    );
  }
  if (!asker.isUnknown) return null;
  return (
    <YStack gap="$2">
      <Notice
        title="It is not known which computer asks"
        message="The list of computers did not load, or this one is not in it."
      />
      <Button self="flex-start" onPress={asker.lookAgain}>
        Look again
      </Button>
    </YStack>
  );
}
