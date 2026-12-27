import { plural, t } from '@lingui/core/macro';
import { BelowRow, Button, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import { XStack } from 'tamagui';

import { AllowButton } from '@/features/nodes/trust';

import { useChangeBackups } from './backup-queries';
import { backupsHref } from './backups-href';
import { useCopyOffers } from './use-copy-offers';

export function CopiesQuestion() {
  const offers = useCopyOffers()?.filter(({ trust }) => trust?.mayAllow) ?? [];
  const { mutate, isPending } = useChangeBackups();
  const [first] = offers;
  if (!first) return null;
  const { displayName } = first;
  return (
    <BelowRow>
      <Text fontSize="$2">
        {plural(offers.length, {
          one: `Shall ${displayName} keep a copy of each backup?`,
          other: 'Shall one of your computers keep a copy of each backup?',
        })}
      </Text>
      <XStack gap="$2" flexWrap="wrap">
        {offers.length === 1 ? (
          <AllowButton node={first} capability="backup" label={t`Keep copies`} />
        ) : (
          <Button size="$3" minH="$true" onPress={() => router.push(backupsHref)}>
            {t`Choose a computer`}
          </Button>
        )}
        <Button
          size="$3"
          minH="$true"
          look="outline"
          busy={isPending}
          onPress={() => mutate({ copiesAsked: true })}
        >
          {t`No, thanks`}
        </Button>
      </XStack>
    </BelowRow>
  );
}
