import { t } from '@lingui/core/macro';
import type { AgentAnswer } from '@tsynapse/api';
import { Swap, useTypedText } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { AttachArea } from '../attachments/attach-area';
import { isAttachmentGone } from '../attachments/gone';
import { useOpenFor } from '../use-open-for';

import { AnswerAttachments } from './answer-attachments';
import { AnswerBar } from './answer-bar';
import { answersTo, answerTo, isOneTap, nothingGiven, type Given } from './answers';
import { useDecide } from './approval-queries';
import { AskedAnswers } from './asked-answers';
import { AskerNotices } from './asker-notices';
import { OneTapChoices, QuestionFields, QuestionText } from './question-fields';
import { doubleTap } from './request';
import { RequestPage, type RequestProps } from './request-page';
import { RequestPlace } from './request-place';
import { answerDraft, useAnswerAttachments } from './use-answer-attachments';
import { goesOutLater, useAsker, whyItCannotHear } from './use-asker';

const notUploaded = t`Not every picture or file is uploaded yet.`;

export function QuestionRequest({ approval, session }: RequestProps) {
  const { questions = [], answers } = approval;
  const asker = useAsker(session);
  const ready = useOpenFor(doubleTap);
  const decide = useDecide(approval.id, asker.isAway);
  const [given, setGiven] = useState<readonly Given[]>(() => questions.map(() => nothingGiven));
  useTypedText(given.map(({ words }) => words).join(''));

  const pending = approval.status === 'pending';
  const isOpen = pending && !approval.keptAnswer;
  const attachments = useAnswerAttachments(approval.id, questions.length, pending);
  const deaf = whyItCannotHear(asker);
  const held = attachments.isUploaded ? undefined : notUploaded;
  const oneTap = isOneTap(questions);
  const complete = answersTo(questions, given, attachments.ids);
  const answered = questions.filter((question, index) =>
    answerTo(question, given[index] ?? nothingGiven, attachments.ids[index]),
  ).length;
  const progress =
    questions.length > 1 ? t`${answered} of ${{ all: questions.length }} answered` : undefined;
  const taking = decide.isPending ? decide.variables?.answers?.[0]?.choices?.[0] : undefined;

  const change = (index: number, changed: Given) =>
    setGiven((before) => before.map((other, place) => (place === index ? changed : other)));
  const answer = (answersGiven: readonly AgentAnswer[] | undefined) => {
    if (!ready || deaf || held || !answersGiven) return;
    decide.mutate(
      { decision: 'allow', answers: answersGiven },
      {
        onError: (error) => {
          if (isAttachmentGone(error)) attachments.uploadAll();
        },
      },
    );
  };
  const send = () => answer(complete);
  const take = (choice: number) => {
    const taken = { ...nothingGiven, choices: [choice] };
    answer(answersTo(questions, [taken], attachments.ids));
  };

  const page = (
    <RequestPage
      approval={approval}
      session={session}
      title={questions.length > 1 ? t`Questions` : t`Question`}
      computer={asker.name}
      decide={decide}
      bar={
        <AnswerBar
          approval={approval}
          decide={decide}
          note={deaf ?? held ?? progress ?? goesOutLater(asker)}
          canSend={!deaf && !held && complete !== undefined}
          hasSend={!oneTap || !attachments.isEmpty || given.some(({ usesWords }) => usesWords)}
          onSend={send}
          onLeave={() => {
            if (ready) decide.mutate({ decision: 'deny' });
          }}
        />
      }
    >
      <RequestPlace approval={approval} session={session} computer={asker.name} />
      {pending ? <AskerNotices asker={asker} /> : null}
      <Swap at={isOpen ? 'question' : 'outcome'}>
        {isOpen ? (
          <YStack gap="$6">
            {questions.map((question, index) => {
              const fields = {
                question,
                given: given[index] ?? nothingGiven,
                onChange: (changed: Given) => change(index, changed),
                onSubmit: send,
              };
              return (
                <YStack key={index} gap="$3">
                  <QuestionText question={question} />
                  {oneTap ? (
                    <OneTapChoices
                      {...fields}
                      sending={taking}
                      disabled={(deaf ?? held) !== undefined || decide.isPending}
                      onTake={take}
                    />
                  ) : (
                    <QuestionFields {...fields} />
                  )}
                  {question.takesAttachments ? (
                    <AnswerAttachments draftName={answerDraft(approval.id, index)} />
                  ) : null}
                </YStack>
              );
            })}
          </YStack>
        ) : (
          <AskedAnswers questions={questions} answers={approval.keptAnswer?.answers ?? answers} />
        )}
      </Swap>
    </RequestPage>
  );
  if (questions.length > 1 || !questions[0]?.takesAttachments) return page;
  return (
    <AttachArea draftName={answerDraft(approval.id, 0)} to={t`your answer`} closed={!isOpen}>
      {page}
    </AttachArea>
  );
}
