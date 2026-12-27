import { t } from '@lingui/core/macro';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

export type Question = {
  readonly text: string;
  readonly yes: string;
  readonly run: () => void;
};

type PanelQuestionProps = {
  readonly question: Question | undefined;
  readonly onAnswer: (agreed: boolean) => void;
};

export function PanelQuestion({ question, onAnswer }: PanelQuestionProps) {
  return (
    <Reveal open={question !== undefined}>
      {question ? (
        <YStack
          role="alertdialog"
          aria-label={question.text}
          gap="$3"
          px="$4"
          py="$3"
          borderTopWidth="$line.hairline"
          borderColor="$borderColor"
        >
          <Text fontSize="$3">{question.text}</Text>
          <XStack gap="$2">
            <Button look="outline" onPress={() => onAnswer(true)}>
              {question.yes}
            </Button>
            <Button look="outline" onPress={() => onAnswer(false)}>{t`Cancel`}</Button>
          </XStack>
        </YStack>
      ) : null}
    </Reveal>
  );
}
