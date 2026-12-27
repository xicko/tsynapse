import { t } from '@lingui/core/macro';
import { Button, EmptyState } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';

import { changeHub, type CheckedHub, type MovedAnswer } from '@/hub/change-hub';

type Question = {
  readonly before: string;
  readonly hubUrl: string;
  readonly answer: (answer: MovedAnswer) => void;
};

function MovedHub({ before, hubUrl, answer }: Question) {
  return (
    <EmptyState
      title={t`Is this your hub at a new address?`}
      message={t`The hub at ${hubUrl} says that it is the one from ${before}. If it is, all that you wrote and turned on for it goes along.`}
    >
      <Button look="primary" onPress={() => answer('along')}>{t`Yes, take all along`}</Button>
      <Button look="outline" onPress={() => answer('apart')}>{t`No, it is another hub`}</Button>
      <Button look="outline" onPress={() => answer('stay')}>{t`Cancel`}</Button>
    </EmptyState>
  );
}

type HubChange = {
  readonly question: ReactNode;
  readonly change: (hub: CheckedHub, beforehand?: () => Promise<unknown>) => Promise<boolean>;
};

export function useHubChange(): HubChange {
  const [question, setQuestion] = useState<Question>();

  const ask = async (before: string, hubUrl: string) => {
    const answer = await new Promise<MovedAnswer>((resolve) => {
      setQuestion({ before, hubUrl, answer: resolve });
    });
    setQuestion(undefined);
    return answer;
  };

  return {
    question: question && <MovedHub {...question} />,
    change: (hub, beforehand) => changeHub(hub, ask, beforehand),
  };
}
