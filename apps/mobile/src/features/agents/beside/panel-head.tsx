import { ArrowLeft, X } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import type { ReactNode, Ref } from 'react';
import { Text, XStack, type TamaguiElement } from 'tamagui';

import { usePanelPlace } from '@/navigation/side-panel/side-panel';

type PanelHeadProps = {
  readonly title: string;
  readonly what: string;
  readonly onClose: () => void;
  readonly closeRef?: Ref<TamaguiElement>;
  readonly children?: ReactNode;
};

export function PanelHead({ title, what, onClose, closeRef, children }: PanelHeadProps) {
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
      <Button
        {...(closeRef ? { ref: closeRef } : {})}
        look="ghost"
        width={44}
        height={44}
        p={0}
        aria-label={isBeside ? `Close ${what}` : 'Back to the agent'}
        icon={isBeside ? <X size={18} /> : <ArrowLeft size={18} />}
        onPress={onClose}
      />
      <Text role="heading" flex={1} minW={0} fontWeight="600" numberOfLines={1}>
        {title}
      </Text>
      {children}
    </XStack>
  );
}
