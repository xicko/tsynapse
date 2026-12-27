import { t } from '@lingui/core/macro';
import { Info } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';
import { oneOff } from '../theme/one-off';
import { IconButton } from './icon-button';

const aroundTheIcon = oneOff(-8, 'the field of 44 reaches over the rows beside it');
const onlyTheIcon = {
  hoverStyle: { bg: 'transparent' },
  pressStyle: { bg: 'transparent', opacity: faded.pressed },
  focusVisibleStyle: { ...focusRing, bg: 'transparent', outlineOffset: aroundTheIcon },
} as const;

export type OnInfo = (label: string) => void;

type WithInfoProps = {
  readonly label: string;
  readonly onInfo?: OnInfo | undefined;
  readonly children: ReactNode;
};

export function WithInfo({ label, onInfo, children }: WithInfoProps) {
  if (!onInfo) return children;
  return (
    <XStack items="center" pointerEvents="box-none">
      <View shrink={1} pointerEvents="none">
        {children}
      </View>
      <IconButton
        label={t`About ${label}`}
        icon={Info}
        iconColor="$textMuted"
        aria-haspopup="dialog"
        my="$-3"
        mx="$-1"
        {...onlyTheIcon}
        onPress={() => onInfo(label)}
      />
    </XStack>
  );
}
