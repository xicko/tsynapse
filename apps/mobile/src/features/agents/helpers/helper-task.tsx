import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { roundMessage } from '../sessions/row-space';
import { useTextSize } from '../text/answer/text-sizes';
import { FoldableText } from '../text/foldable-text';

type HelperTaskProps = {
  readonly id: string;
  readonly title: string;
  readonly children: string;
};

export function HelperTask({ id, title, children }: HelperTaskProps) {
  const { letters, height } = useTextSize('normal');
  if (children === '') return null;
  return (
    <YStack px="$4" py="$2.5" gap="$1" rounded={roundMessage} bg="$field">
      <Text role="heading" fontSize="$1" color="$textMuted">
        {title}
      </Text>
      <FoldableText id={id} kind="prose" fontSize={letters} lineHeight={height}>
        {children}
      </FoldableText>
    </YStack>
  );
}
