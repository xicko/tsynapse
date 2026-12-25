import type { AgentForkLink, AgentSession } from '@tsynapse/api';
import { ArrowUpLeft } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { openSession } from '../open-agent';
import { SessionLink } from '../session-link';
import { revealHidden } from '../text/plain-text';

const originWords = ({ title }: AgentForkLink) =>
  `Goes on from an answer in “${revealHidden(title)}”`;

type ForksMadeProps = {
  readonly made: readonly AgentForkLink[];
  readonly inGap: '$2' | '$3';
};

export function ForksMade({ made, inGap }: ForksMadeProps) {
  return (
    <Reveal open={made.length > 0} inGap={inGap}>
      <YStack>
        {made.map(({ sessionId, title }) => (
          <SessionLink
            key={sessionId}
            label={`Went on from here in “${revealHidden(title)}”`}
            sessionId={sessionId}
          />
        ))}
      </YStack>
    </Reveal>
  );
}

type SessionProps = { readonly session: AgentSession };

export function ForkOrigin({ session: { forkedFrom } }: SessionProps) {
  if (!forkedFrom) return null;
  const { sessionId, sequence } = forkedFrom;
  return (
    <Button look="outline" icon={ArrowUpLeft} onPress={() => openSession(sessionId, sequence)}>
      {originWords(forkedFrom)}
    </Button>
  );
}

export function LinkedSessions({ session: { forkedFrom, forks = [] } }: SessionProps) {
  return (
    <>
      {forkedFrom ? (
        <SessionLink
          label={originWords(forkedFrom)}
          sessionId={forkedFrom.sessionId}
          sequence={forkedFrom.sequence}
        />
      ) : null}
      {forks.map(({ sessionId, title }) => (
        <SessionLink
          key={sessionId}
          label={`“${revealHidden(title)}” went on from an answer here`}
          sessionId={sessionId}
        />
      ))}
    </>
  );
}
