import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { FoldableText } from '../text/foldable-text';

type HelperTaskProps = {
  readonly id: string;
  readonly title: string;
  readonly children: string;
};

export function HelperTask({ id, title, children }: HelperTaskProps) {
  if (children === '') return null;
  return (
    <YStack
      p="$3"
      gap="$1"
      rounded="$4"
      bg="$surface"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <Text role="heading" fontSize="$1" color="$textMuted">
        {title}
      </Text>
      <FoldableText id={id} kind="prose">
        {children}
      </FoldableText>
    </YStack>
  );
}
