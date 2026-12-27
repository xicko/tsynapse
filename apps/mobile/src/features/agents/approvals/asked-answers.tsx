import { plural } from '@lingui/core/macro';
import type { AgentAnswer, AgentAttachment, AgentQuestion } from '@tsynapse/api';
import { View, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

import { AttachmentsShown } from '../attachments/attachments-shown';

import { inWords } from './answers';

type AskedAnswersProps = {
  readonly questions: readonly AgentQuestion[];
  readonly answers: readonly AgentAnswer[] | undefined;
  readonly attachments?: readonly AgentAttachment[] | undefined;
};

type AnswerProps = {
  readonly words: string;
  readonly ids: readonly string[];
  readonly attachments: readonly AgentAttachment[];
};

function Answer({ words, ids, attachments }: AnswerProps) {
  const shown = attachments.filter(({ id }) => ids.includes(id));
  const unseen = ids.length - shown.length;
  return (
    <>
      {words ? <PlainText>{words}</PlainText> : null}
      {shown.length > 0 ? (
        <View pt="$1">
          <AttachmentsShown attachments={shown} />
        </View>
      ) : null}
      {unseen > 0 ? (
        <PlainText fontSize="$2" color="$textMuted">
          {plural(unseen, {
            one: 'With a picture or file',
            other: 'With # pictures or files',
          })}
        </PlainText>
      ) : null}
    </>
  );
}

export function AskedAnswers({ questions, answers = [], attachments = [] }: AskedAnswersProps) {
  return (
    <YStack gap="$3">
      {questions.map((question, index) => (
        <YStack key={index} gap="$1">
          <PlainText fontSize="$2" color="$textMuted">
            {question.text}
          </PlainText>
          <Answer
            words={inWords(question, answers[index])}
            ids={answers[index]?.attachments ?? []}
            attachments={attachments}
          />
        </YStack>
      ))}
    </YStack>
  );
}
