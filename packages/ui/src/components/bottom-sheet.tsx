import { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { SheetManager } from '../sheets';
import { SheetFrame } from '../sheets/sheet-frame';
import type { SheetForm } from '../sheets/sheet-frame-props';
import { IconButton } from './icon-button';
import { Reveal } from './reveal';
import { Text } from './text';

type BottomSheetProps = {
  readonly id: string;
  readonly title: string;
  readonly titleLines?: number;
  readonly subtitle?: string | undefined;
  readonly inWideWindow?: SheetForm;
  readonly scrolls?: boolean;
  readonly children: ReactNode;
};

type SheetHeaderProps = Pick<BottomSheetProps, 'title' | 'titleLines' | 'subtitle'> & {
  readonly onClose: () => void;
};

function SheetHeader({ title, titleLines = 2, subtitle, onClose }: SheetHeaderProps) {
  return (
    <XStack justify="space-between" items="center">
      <YStack flex={1} justify="center">
        <Text role="heading" fontSize="$5" fontWeight="600" numberOfLines={titleLines}>
          {title}
        </Text>
        <Reveal open={Boolean(subtitle)}>
          <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
            {subtitle}
          </Text>
        </Reveal>
      </YStack>
      <IconButton label="Close" icon={X} onPress={onClose} />
    </XStack>
  );
}

export function BottomSheet({
  id,
  title,
  titleLines,
  subtitle,
  inWideWindow = 'dialog',
  scrolls = true,
  children,
}: BottomSheetProps) {
  const close = () => void SheetManager.hide(id);
  return (
    <SheetFrame
      id={id}
      title={title}
      inWideWindow={inWideWindow}
      scrolls={scrolls}
      header={<SheetHeader {...{ title, titleLines, subtitle }} onClose={close} />}
      onClose={close}
    >
      {children}
    </SheetFrame>
  );
}
