import { YStack } from 'tamagui';

import { FoldableText } from '../text/foldable-text';
import { markedParts } from '../text/marked-text';

type MarkedPromptProps = {
  readonly id: string;
  readonly children: string;
  readonly isFromMany: boolean;
};

export function MarkedPrompt({ id, children, isFromMany }: MarkedPromptProps) {
  return (
    <YStack gap="$2" minW={0}>
      {markedParts(children).map(({ text, isQuoted }, index) => (
        <YStack
          key={index}
          minW={0}
          {...(isQuoted && isFromMany
            ? { pl: '$3', borderLeftWidth: 2, borderColor: '$borderColor' }
            : {})}
        >
          <FoldableText id={`${id}-${index.toString()}`} kind="prose">
            {text}
          </FoldableText>
        </YStack>
      ))}
    </YStack>
  );
}
