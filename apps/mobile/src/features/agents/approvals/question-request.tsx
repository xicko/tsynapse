import type { AgentAnswer } from '@tsynapse/api';
import { Swap, useTypedText } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { useOpenFor } from '../use-open-for';

import { AnswerBar } from './answer-bar';
import { answersTo, isOneTap, nothingGiven, type Given } from './answers';
import { useDecide } from './approval-queries';
import { AskedAnswers } from './asked-answers';
import { AskerNotices } from './asker-notices';
import { OneTapChoices, QuestionFields, QuestionText } from './question-fields';
import { doubleTap } from './request';
import { RequestPage, type RequestProps } from './request-page';
import { RequestPlace } from './request-place';
import { useAsker, whyItCannotHear } from './use-asker';

export function QuestionRequest({ approval, session }: RequestProps) {
  const { questions = [], answers } = approval;
  const asker = useAsker(session);
  const ready = useOpenFor(doubleTap);
  const decide = useDecide(approval.id);
  const [given, setGiven] = useState<readonly Given[]>(() => questions.map(() => nothingGiven));
  useTypedText(given.map(({ words }) => words).join(''));

  const pending = approval.status === 'pending';
  const deaf = whyItCannotHear(asker);
  const oneTap = isOneTap(questions);
  const complete = answersTo(questions, given);
  const answered = questions.filter((question, index) =>
    answersTo([question], [given[index] ?? nothingGiven]),
  ).length;
  const progress = questions.length > 1 ? `${answered} of ${questions.length} answered` : undefined;
  const taken = decide.isPending ? decide.variables?.answers?.[0]?.choices?.[0] : undefined;

  const change = (index: number, changed: Given) =>
    setGiven((before) => before.map((other, place) => (place === index ? changed : other)));
  const answer = (answersGiven: readonly AgentAnswer[] | undefined) => {
    if (ready && !deaf && answersGiven) decide.mutate({ decision: 'allow', answers: answersGiven });
  };
  const send = () => answer(complete);

  return (
    <RequestPage
      approval={approval}
      session={session}
      title={questions.length > 1 ? 'Questions' : 'Question'}
      decide={decide}
      bar={
        <AnswerBar
          approval={approval}
          decide={decide}
          note={deaf ?? progress}
          canSend={!deaf && complete !== undefined}
          hasSend={!oneTap || given.some(({ usesWords }) => usesWords)}
          onSend={send}
          onLeave={() => {
            if (ready) decide.mutate({ decision: 'deny' });
          }}
        />
      }
    >
      <RequestPlace approval={approval} session={session} computer={asker.name} />
      {pending ? <AskerNotices asker={asker} /> : null}
      <Swap at={pending ? 'question' : 'outcome'}>
        {pending ? (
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
                      sending={taken}
                      disabled={deaf !== undefined || decide.isPending}
                      onTake={(choice) => answer([{ choices: [choice] }])}
                    />
                  ) : (
                    <QuestionFields {...fields} />
                  )}
                </YStack>
              );
            })}
          </YStack>
        ) : (
          <AskedAnswers questions={questions} answers={answers} />
        )}
      </Swap>
    </RequestPage>
  );
}
