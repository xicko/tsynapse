import { t } from '@lingui/core/macro';
import { X } from '@tamagui/lucide-icons';
import { use, type ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { SheetManager } from '../sheets';
import { AboveContent } from '../sheets/above-content';
import { SheetFrame } from '../sheets/sheet-frame';
import type { SheetForm } from '../sheets/sheet-frame-props';
import { oneLineOrTwo } from '../theme/letters';

import { IconButton } from './icon-button';
import { Reveal } from './reveal';
import { Text } from './text';

type BottomSheetProps = {
  readonly id: string;
  readonly title: string;
  readonly titleLines?: number;
  readonly subtitle?: string | undefined;
  readonly inWideWindow?: SheetForm;
  readonly fillsPhone?: boolean;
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
          <Text fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
            {subtitle}
          </Text>
        </Reveal>
      </YStack>
      <IconButton label={t`Close`} icon={X} onPress={onClose} />
    </XStack>
  );
}

export function BottomSheet({
  id,
  title,
  titleLines,
  subtitle,
  inWideWindow = 'dialog',
  fillsPhone = false,
  scrolls = true,
  children,
}: BottomSheetProps) {
  const above = use(AboveContent);
  const close = () => void SheetManager.hide(id);
  return (
    <SheetFrame
      id={id}
      title={title}
      inWideWindow={inWideWindow}
      fillsPhone={fillsPhone}
      scrolls={scrolls}
      header={<SheetHeader {...{ title, titleLines, subtitle }} onClose={close} />}
      onClose={close}
    >
      {above}
      {children}
    </SheetFrame>
  );
}
