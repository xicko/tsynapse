import { t } from '@lingui/core/macro';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { WakeOffer } from '@/features/files/wake-offer';

import type { Asker } from './use-asker';

type AskerProps = { readonly asker: Asker };

function WhyNotReached({ asker }: AskerProps) {
  if (asker.isAway) {
    return (
      <YStack gap="$2">
        <Notice title={t`${{ computer: asker.name }} is not connected`} />
        <WakeOffer computer={asker.computer} inGap="$2" then={t`Then it gets your answer.`} />
      </YStack>
    );
  }
  return (
    <YStack gap="$2">
      <Notice
        title={t`It is not known which computer asks`}
        message={t`The list of computers did not load, or this one is not in it.`}
      />
      <Button self="flex-start" onPress={asker.lookAgain}>
        {t`Look again`}
      </Button>
    </YStack>
  );
}

export function AskerNotices({ asker }: AskerProps) {
  return (
    <Reveal open={asker.isAway || asker.isUnknown} inGap="$4">
      <WhyNotReached asker={asker} />
    </Reveal>
  );
}
