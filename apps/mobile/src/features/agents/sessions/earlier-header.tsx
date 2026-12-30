import { t } from '@lingui/core/macro';
import { ChevronUp } from '@tamagui/lucide-icons';
import { Problem, QuietButton, scale, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import type { EarlierEvents } from './timeline';

const earlierHeight = scale.size[10];

type EarlierHeaderProps = {
  readonly earlier: Omit<EarlierEvents, 'loaded' | 'forget'>;
  readonly start: string;
  readonly removed: string;
  readonly origin?: ReactNode;
};

export function EarlierHeader({ earlier, start, removed, origin }: EarlierHeaderProps) {
  const { available, loading, failed, load } = earlier;
  return (
    <YStack minH={earlierHeight} items="center" justify="center" gap="$2">
      {loading ? <Waiting wordless label={t`Loading what happened before`} /> : null}
      {failed && !loading ? <Problem>{t`Could not load what happened before.`}</Problem> : null}
      {available && !loading ? (
        <QuietButton icon={ChevronUp} onPress={load}>
          {t`Show earlier`}
        </QuietButton>
      ) : null}
      {available || loading ? null : (
        <>
          <Text text="center" fontSize="$1" color="$textMuted">
            {earlier.removed ? removed : start}
          </Text>
          {origin}
        </>
      )}
    </YStack>
  );
}
