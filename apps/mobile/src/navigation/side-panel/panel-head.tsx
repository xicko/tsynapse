import { ArrowLeft, X } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import type { ReactNode, Ref } from 'react';
import { Text, XStack, type TamaguiElement } from 'tamagui';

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
      minH={56}
      borderBottomWidth={1}
      borderColor="$borderColor"
    >
      <IconButton
        {...(closeRef ? { ref: closeRef } : {})}
        label={isBeside ? `Close ${what}` : 'Back to the agent'}
        icon={isBeside ? X : ArrowLeft}
        iconSize={18}
        onPress={onClose}
      />
      <Text role="heading" flex={1} minW={0} fontWeight="600" numberOfLines={1}>
        {title}
      </Text>
      {children}
    </XStack>
  );
}
