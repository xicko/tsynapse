import { t } from '@lingui/core/macro';
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import { useWindowDimensions } from 'react-native';
import { XStack } from 'tamagui';

import { Button, inOneLineOrTwo } from '../../components/button';
import { IconButton } from '../../components/icon-button';
import { Text } from '../../components/text';
import { oneLineOrTwo } from '../../theme/letters';

const largeText = 1.3;

type MonthHeadProps = {
  readonly title: string;
  readonly short?: string;
  readonly unit: 'month' | 'year';
  readonly hasBefore: boolean;
  readonly hasAfter: boolean;
  readonly disabled: boolean;
  readonly onBefore: () => void;
  readonly onAfter: () => void;
  readonly onTitle?: () => void;
};

export function MonthHead({
  title,
  short = title,
  unit,
  hasBefore,
  hasAfter,
  disabled,
  onBefore,
  onAfter,
  onTitle,
}: MonthHeadProps) {
  const isMirrored = useDirection() === 'rtl';
  const picksDay = unit === 'month';
  const isLarge = useWindowDimensions().fontScale > largeText;
  const shown = isLarge ? short : title;
  return (
    <XStack items="center" justify="space-between" gap="$2">
      <IconButton
        large
        icon={isMirrored ? ChevronRight : ChevronLeft}
        label={picksDay ? t`The month before` : t`The year before`}
        disabled={disabled || !hasBefore}
        onPress={onBefore}
      />
      {onTitle ? (
        <Button
          look="ghost"
          shrink={1}
          minH="$8"
          px={isLarge ? '$1' : '$3'}
          disabled={disabled}
          aria-label={picksDay ? t`${title}. Choose another month` : t`${title}. Back to the days`}
          aria-expanded={!picksDay}
          iconAfter={picksDay ? ChevronDown : ChevronUp}
          onPress={onTitle}
        >
          <Button.Text
            shrink={1}
            fontSize="$4"
            fontWeight="600"
            {...inOneLineOrTwo()}
            aria-live="polite"
          >
            {shown}
          </Button.Text>
        </Button>
      ) : (
        <Text
          shrink={1}
          fontSize="$4"
          fontWeight="600"
          numberOfLines={oneLineOrTwo()}
          aria-live="polite"
        >
          {shown}
        </Text>
      )}
      <IconButton
        large
        icon={isMirrored ? ChevronLeft : ChevronRight}
        label={picksDay ? t`The month after` : t`The year after`}
        disabled={disabled || !hasAfter}
        onPress={onAfter}
      />
    </XStack>
  );
}
