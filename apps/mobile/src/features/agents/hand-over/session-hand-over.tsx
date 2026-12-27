import { t } from '@lingui/core/macro';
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
          label={t`At a usage limit`}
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
  const next = providerName(toProvider);
  const own = providerName(provider);
  if (waits) return t`${next} goes on with this task. ${own} waits for it`;
  return t`${next} took this task over`;
}

export function SharedTask({ session }: { readonly session: AgentSession }) {
  const { fromId, fromProvider, toId } = session.handOver ?? {};
  const before = fromProvider && providerName(fromProvider);
  return (
    <Reveal open={toId !== undefined || fromId !== undefined} appears follows inGap="$2">
      {toId ? <SessionLink label={wordsOf(session)} sessionId={toId} /> : null}
      {fromId ? (
        <SessionLink
          label={before ? t`Took over from ${before}` : t`Took over from another agent`}
          sessionId={fromId}
        />
      ) : null}
    </Reveal>
  );
}
