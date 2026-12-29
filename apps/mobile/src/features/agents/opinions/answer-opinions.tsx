import type { AgentOpinion, AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';

import { isOpinion } from '../overview/arrange-sessions';

import { useOpinions } from './opinion-queries';

type AnswerOpinions = {
  readonly mayAsk: boolean;
  readonly made: readonly AgentOpinion[];
  readonly judgedId: string;
};

const Opinions = createContext<AnswerOpinions>({ mayAsk: false, made: [], judgedId: '' });

export const isAtWork = ({ state }: AgentOpinion) => state === 'working';

type AnswerOpinionsOfProps = { readonly session: AgentSession; readonly children: ReactNode };

export function AnswerOpinionsOf({ session, children }: AnswerOpinionsOfProps) {
  const made = useOpinions(session);
  const mayAsk = !isOpinion(session) && !made.some(isAtWork);
  return <Opinions value={{ mayAsk, made, judgedId: session.id }}>{children}</Opinions>;
}

export function useAnswerOpinions(sequence: number | undefined): AnswerOpinions {
  const { mayAsk, made, judgedId } = use(Opinions);
  return {
    mayAsk,
    judgedId,
    made: sequence === undefined ? [] : made.filter((opinion) => opinion.sequence === sequence),
  };
}
