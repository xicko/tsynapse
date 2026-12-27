import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import { XStack } from 'tamagui';

import { Button } from '../../components/button';
import { IconButton } from '../../components/icon-button';
import { Text } from '../../components/text';

type MonthHeadProps = {
  readonly title: string;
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
  return (
    <XStack items="center" justify="space-between" gap="$2">
      <IconButton
        large
        icon={isMirrored ? ChevronRight : ChevronLeft}
        label={`The ${unit} before`}
        disabled={disabled || !hasBefore}
        onPress={onBefore}
      />
      {onTitle ? (
        <Button
          look="ghost"
          shrink={1}
          minH="$8"
          px="$3"
          disabled={disabled}
          aria-label={picksDay ? `${title}. Choose another month` : `${title}. Back to the days`}
          aria-expanded={!picksDay}
          iconAfter={picksDay ? ChevronDown : ChevronUp}
          onPress={onTitle}
        >
          <Button.Text
            shrink={1}
            fontSize="$4"
            fontWeight="600"
            numberOfLines={1}
            aria-live="polite"
          >
            {title}
          </Button.Text>
        </Button>
      ) : (
        <Text shrink={1} fontSize="$4" fontWeight="600" numberOfLines={1} aria-live="polite">
          {title}
        </Text>
      )}
      <IconButton
        large
        icon={isMirrored ? ChevronLeft : ChevronRight}
        label={`The ${unit} after`}
        disabled={disabled || !hasAfter}
        onPress={onAfter}
      />
    </XStack>
  );
}
