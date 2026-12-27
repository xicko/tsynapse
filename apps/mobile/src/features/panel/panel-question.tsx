import { t } from '@lingui/core/macro';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { useEffect, useRef, type ComponentRef } from 'react';
import { XStack, YStack } from 'tamagui';

export type Question = {
  readonly text: string;
  readonly yes: string;
  readonly because: 'lost' | 'access';
  readonly run: () => void;
};

type AskedProps = {
  readonly question: Question;
  readonly onAnswer: (agreed: boolean) => void;
};

function Asked({ question: { text, yes, because }, onAnswer }: AskedProps) {
  const first = useRef<ComponentRef<typeof Button>>(null);
  const startsOnCancel = because === 'lost';
  useEffect(() => {
    if (first.current instanceof HTMLElement) first.current.focus();
  }, []);
  return (
    <YStack
      role="alertdialog"
      aria-label={text}
      gap="$3"
      px="$4"
      py="$3"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <Text fontSize="$3">{text}</Text>
      <XStack gap="$2">
        <Button
          ref={startsOnCancel ? first : null}
          look="outline"
          onPress={() => onAnswer(false)}
        >{t`Cancel`}</Button>
        <Button
          ref={startsOnCancel ? null : first}
          look={because === 'lost' ? 'danger' : 'primary'}
          onPress={() => onAnswer(true)}
        >
          {yes}
        </Button>
      </XStack>
    </YStack>
  );
}

type PanelQuestionProps = {
  readonly question: Question | undefined;
  readonly onAnswer: (agreed: boolean) => void;
};

export function PanelQuestion({ question, onAnswer }: PanelQuestionProps) {
  return (
    <Reveal open={question !== undefined}>
      {question ? <Asked key={question.text} question={question} onAnswer={onAnswer} /> : null}
    </Reveal>
  );
}
