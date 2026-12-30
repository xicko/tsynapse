import { t } from '@lingui/core/macro';
import { ChoiceGroup, Reveal, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { moreThanUsual } from './add-computer';
import { capabilityName } from './capabilities';
import type { Example } from './use-examples';

type LikeAnotherProps = {
  readonly examples: readonly Example[];
  readonly chosen: Example | undefined;
  readonly onChoose: (nodeId: string) => void;
};

function WhatItOffers({ offered, leavesOutAgents }: Example) {
  const names = moreThanUsual(offered).map(capabilityName).join(', ');
  return (
    <YStack gap="$2">
      <Text color="$textMuted">{t`It offers: ${names}. Then press Allow in its settings.`}</Text>
      {leavesOutAgents ? (
        <Text color="$textMuted">
          {t`Without agents, because their folders are not in the home folder there.`}
        </Text>
      ) : null}
    </YStack>
  );
}

export function LikeAnother({ examples, chosen, onChoose }: LikeAnotherProps) {
  if (examples.length === 0) return null;
  return (
    <YStack gap="$2">
      <ChoiceGroup
        label={t`Offer the same as`}
        choices={[
          { value: '', label: t`No other one` },
          ...examples.map(({ id, name }) => ({ value: id, label: name })),
        ]}
        selected={chosen?.id ?? ''}
        onSelect={onChoose}
      />
      <Reveal open={chosen !== undefined} inGap="$2">
        {chosen ? <WhatItOffers {...chosen} /> : null}
      </Reveal>
    </YStack>
  );
}
