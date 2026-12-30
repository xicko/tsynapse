import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentSession } from '@tsynapse/api';
import { Button, Reveal } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { showFailure } from '@/hub/show-failure';

import { modelName } from '../running-model';
import { useSessionProvider } from '../use-providers';

import { otherModel, type OtherModel } from './other-model';
import { useAnswerOverload, type OverloadAnswer } from './overload-queries';

function costWords(costs: OtherModel['costs'], other: string, model: string): string {
  if (costs === 'more') return t`${other} costs more than ${model}.`;
  if (costs === 'less') return t`${other} costs less than ${model}.`;
  return t`${other} may cost more than ${model}.`;
}

type AskedProps = {
  readonly session: AgentSession;
  readonly provider: AgentProvider | undefined;
};

function Asked({ session, provider }: AskedProps) {
  const { mutate, isPending, variables } = useAnswerOverload(session.id);
  const { model: id, tries = false } = session.overload ?? {};
  const model = id ? modelName(id, provider) : t`The model`;
  const other = otherModel(session, provider);
  const otherName = modelName(other?.id ?? '', provider);
  const state = tries ? t`The agent keeps trying by itself.` : t`The agent stopped.`;
  const answer = (given: OverloadAnswer) => ({
    look: 'outline' as const,
    disabled: isPending,
    busy: isPending && variables?.answer === given.answer,
    onPress: () =>
      mutate(given, { onError: (error) => showFailure(t`Your answer did not arrive`, error) }),
  });
  return (
    <Notice
      title={t`${model} is overloaded`}
      message={[state, other && costWords(other.costs, otherName, model)].filter(Boolean).join(' ')}
    >
      <XStack flexWrap="wrap" gap="$2">
        {other ? (
          <Button {...answer({ answer: 'switch', model: other.id })}>
            {t`Continue with ${{ otherName }}`}
          </Button>
        ) : null}
        <Button {...answer({ answer: 'again' })}>{t`Try again`}</Button>
        <Button {...answer({ answer: 'wait' })}>{t`Wait`}</Button>
      </XStack>
    </Notice>
  );
}

export function OverloadCard({ session }: { readonly session: AgentSession }) {
  const provider = useSessionProvider(session);
  return (
    <Reveal open={session.overload !== undefined} appears>
      <Asked session={session} provider={provider} />
    </Reveal>
  );
}
