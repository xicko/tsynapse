import type { AgentAnswer, AgentQuestion } from '@tsynapse/api';
import { YStack } from 'tamagui';

import { PlainText } from '../text/plain-text-view';

import { inWords } from './answers';

type AskedAnswersProps = {
  readonly questions: readonly AgentQuestion[];
  readonly answers: readonly AgentAnswer[] | undefined;
};

export function AskedAnswers({ questions, answers = [] }: AskedAnswersProps) {
  return (
    <YStack gap="$3">
      {questions.map((question, index) => {
        const answer = inWords(question, answers[index]);
        return (
          <YStack key={index} gap="$1">
            <PlainText fontSize="$2" color="$textMuted">
              {question.text}
            </PlainText>
            {answer ? <PlainText>{answer}</PlainText> : null}
          </YStack>
        );
      })}
    </YStack>
  );
}
