import { t } from '@lingui/core/macro';
import { ArrowLeft, X } from '@tamagui/lucide-icons';
import { IconButton, Text } from '@tsynapse/ui';
import type { ReactNode, Ref } from 'react';
import { XStack, type TamaguiElement } from 'tamagui';

import { usePanelPlace } from './side-panel';

type PanelHeadProps = {
  readonly title: string;
  readonly what: string;
  readonly back: string;
  readonly onClose: () => void;
  readonly closeRef?: Ref<TamaguiElement>;
  readonly children?: ReactNode;
};

export function PanelHead({ title, what, back, onClose, closeRef, children }: PanelHeadProps) {
  const isBeside = usePanelPlace() === 'beside';
  return (
    <XStack
      items="center"
      gap="$2"
      px="$2"
      minH="$bar"
      borderBottomWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <IconButton
        {...(closeRef ? { ref: closeRef } : {})}
        label={isBeside ? t`Close ${what}` : back}
        icon={isBeside ? X : ArrowLeft}
        iconSize="$icon.standard"
        onPress={onClose}
      />
      <Text role="heading" flex={1} minW={0} fontWeight="600" numberOfLines={1}>
        {title}
      </Text>
      {children}
    </XStack>
  );
}
