import { t } from '@lingui/core/macro';
import { Pin } from '@tamagui/lucide-icons';
import { Badge, endGoesBelow, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

const inOneLine = { grow: 1, shrink: 0, flexBasis: 'auto', minW: 0, maxW: '100%' } as const;

type CardHeadProps = {
  readonly state: ReactNode;
  readonly archived?: boolean | undefined;
  readonly news: boolean;
  readonly pinned: boolean;
  readonly progress: string | undefined;
  readonly when: string;
};

export function CardHead({ state, archived = false, news, pinned, progress, when }: CardHeadProps) {
  return (
    <XStack {...endGoesBelow} items="center" columnGap="$3">
      <View {...inOneLine}>{state}</View>
      <XStack items="center" gap="$2" maxW="100%">
        {archived ? <Badge>{t`Archived`}</Badge> : null}
        {news ? <Badge tone="accent">{t`New`}</Badge> : null}
        {pinned ? <Pin size="$icon.small" color="$textMuted" /> : null}
        {progress ? (
          <Text shrink={1} fontSize="$2" color="$textMuted" numberOfLines={1}>
            {progress}
          </Text>
        ) : null}
        <Text shrink={0} fontSize="$2" color="$textMuted">
          {when}
        </Text>
      </XStack>
    </XStack>
  );
}
