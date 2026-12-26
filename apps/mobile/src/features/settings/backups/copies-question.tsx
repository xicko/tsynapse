import { Button } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';
import { Text, XStack, YStack } from 'tamagui';

import { AllowButton } from '@/features/nodes/trust';
import { openSheet } from '@/sheets/open-sheet';

import { useChangeBackups } from './backup-queries';
import { useCopyOffers } from './use-copy-offers';

export function CopiesQuestion() {
  const offers = useCopyOffers().filter(({ trust }) => trust?.mayAllow);
  const { mutate, isPending } = useChangeBackups();
  const [first] = offers;
  if (!first) return null;
  return (
    <YStack gap="$2" px="$4" pb="$3">
      <Text fontSize="$2">
        {offers.length === 1
          ? `Shall ${first.displayName} keep a copy of each backup?`
          : 'Shall one of your computers keep a copy of each backup?'}
      </Text>
      <XStack gap="$2" flexWrap="wrap">
        {offers.length === 1 ? (
          <AllowButton node={first} capability="backup" label="Keep copies" />
        ) : (
          <Button size="$3" minH={44} onPress={() => void openSheet('backup-sheet')}>
            Choose a computer
          </Button>
        )}
        <Button
          size="$3"
          minH={44}
          look="outline"
          busy={isPending}
          onPress={() => mutate({ copiesAsked: true })}
        >
          No, thanks
        </Button>
      </XStack>
    </YStack>
  );
}
