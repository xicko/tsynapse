import type { AgentOpinion, AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';

import { isOpinion } from '../overview/arrange-sessions';

import { useOpinions } from './opinion-queries';

type AnswerOpinions = { readonly mayAsk: boolean; readonly made: readonly AgentOpinion[] };

const Opinions = createContext<AnswerOpinions>({ mayAsk: false, made: [] });

export const isAtWork = ({ state }: AgentOpinion) => state === 'working';

type AnswerOpinionsOfProps = { readonly session: AgentSession; readonly children: ReactNode };

export function AnswerOpinionsOf({ session, children }: AnswerOpinionsOfProps) {
  const made = useOpinions(session);
  const mayAsk = !isOpinion(session) && !made.some(isAtWork);
  return <Opinions value={{ mayAsk, made }}>{children}</Opinions>;
}

export function useAnswerOpinions(sequence: number | undefined): AnswerOpinions {
  const { mayAsk, made } = use(Opinions);
  return {
    mayAsk,
    made: sequence === undefined ? [] : made.filter((opinion) => opinion.sequence === sequence),
  };
}
