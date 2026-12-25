import type { AgentSession } from '@tsynapse/api';
import { ChoiceGroup, Reveal } from '@tsynapse/ui';

import { providerName } from '../names';
import { SessionLink } from '../session-link';

import { useSessionRule } from './hand-over-queries';
import { handOverChoices, limitWords, type HandOverChoice } from './hand-over-words';

type LimitChoiceProps = {
  readonly session: AgentSession;
  readonly choice: HandOverChoice;
  readonly onChange: (choice: HandOverChoice) => void;
};

export function LimitChoice({ session, choice, onChange }: LimitChoiceProps) {
  const rule = useSessionRule(session);
  return (
    <Reveal open={rule !== undefined} inGap="$5">
      {rule ? (
        <ChoiceGroup
          label="At a usage limit"
          choices={handOverChoices(rule.target)}
          selected={choice}
          onSelect={onChange}
          hint={limitWords(choice, rule)}
        />
      ) : null}
    </Reveal>
  );
}

function wordsOf({ provider, handOver }: AgentSession): string {
  const { toProvider = '', waits } = handOver ?? {};
  const name = providerName(toProvider);
  if (waits) return `${name} goes on with this task. ${providerName(provider)} waits for it`;
  return `${name} took this task over`;
}

export function SharedTask({ session }: { readonly session: AgentSession }) {
  const { fromId, fromProvider = '', toId } = session.handOver ?? {};
  return (
    <Reveal open={toId !== undefined || fromId !== undefined} appears follows inGap="$2">
      {toId ? <SessionLink label={wordsOf(session)} sessionId={toId} /> : null}
      {fromId ? (
        <SessionLink
          label={`Took over from ${fromProvider ? providerName(fromProvider) : 'another agent'}`}
          sessionId={fromId}
        />
      ) : null}
    </Reveal>
  );
}
