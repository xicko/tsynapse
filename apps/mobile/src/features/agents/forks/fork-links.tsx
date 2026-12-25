import type { AgentForkLink, AgentSession } from '@tsynapse/api';
import { ArrowUpLeft, ArrowUpRight } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { openSession } from '../open-agent';
import { SessionLink } from '../session-link';
import { revealHidden } from '../text/plain-text';

const originWords = ({ title }: AgentForkLink) => `Goes on from “${revealHidden(title)}”`;

const madeWords = ({ title }: AgentForkLink) => `Went on in “${revealHidden(title)}”`;

type OutlinedLinkProps = {
  readonly icon: typeof ArrowUpLeft;
  readonly sessionId: string;
  readonly sequence?: number;
  readonly children: string;
};

function OutlinedLink({ icon, sessionId, sequence, children }: OutlinedLinkProps) {
  return (
    <Button
      look="outline"
      icon={icon}
      color="$textMuted"
      onPress={() => openSession(sessionId, sequence)}
    >
      {children}
    </Button>
  );
}

export function ForksMade({ made }: { readonly made: readonly AgentForkLink[] }) {
  return (
    <Reveal open={made.length > 0} inGap="$3">
      <YStack items="flex-start" gap="$2">
        {made.map((link) => (
          <OutlinedLink key={link.sessionId} icon={ArrowUpRight} sessionId={link.sessionId}>
            {madeWords(link)}
          </OutlinedLink>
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
    <OutlinedLink icon={ArrowUpLeft} sessionId={sessionId} sequence={sequence}>
      {originWords(forkedFrom)}
    </OutlinedLink>
  );
}

export function LinkedSessions({ session: { forkedFrom, forks = [] } }: SessionProps) {
  if (!forkedFrom && forks.length === 0) return null;
  return (
    <YStack mx="$-2">
      {forkedFrom ? (
        <SessionLink
          label={originWords(forkedFrom)}
          sessionId={forkedFrom.sessionId}
          sequence={forkedFrom.sequence}
        />
      ) : null}
      {forks.map((link) => (
        <SessionLink key={link.sessionId} label={madeWords(link)} sessionId={link.sessionId} />
      ))}
    </YStack>
  );
}
