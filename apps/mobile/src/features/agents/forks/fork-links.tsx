import type { AgentForkLink, AgentSession } from '@tsynapse/api';
import { ArrowUpLeft, ArrowUpRight } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { openSession } from '../open-agent';
import { SessionLink } from '../session-link';
import { revealHidden } from '../text/plain-text';

const originWords = ({ title }: AgentForkLink) => `Goes on from “${revealHidden(title)}”`;

const judgedWords = ({ title }: AgentForkLink) => `Second opinion on “${revealHidden(title)}”`;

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

function originOf({ forkedFrom, opinionOf }: AgentSession) {
  if (forkedFrom) {
    const { sessionId, sequence } = forkedFrom;
    return { sessionId, sequence, label: originWords(forkedFrom) };
  }
  if (!opinionOf) return undefined;
  const { sessionId, sequence } = opinionOf;
  return { sessionId, label: judgedWords(opinionOf), ...(sequence > 0 ? { sequence } : {}) };
}

export function ForkOrigin({ session }: SessionProps) {
  const origin = originOf(session);
  if (!origin) return null;
  const { label, ...place } = origin;
  return (
    <OutlinedLink icon={ArrowUpLeft} {...place}>
      {label}
    </OutlinedLink>
  );
}

export function LinkedSessions({ session }: SessionProps) {
  const { forks = [] } = session;
  const origin = originOf(session);
  if (!origin && forks.length === 0) return null;
  return (
    <YStack mx="$-2">
      {origin ? <SessionLink {...origin} /> : null}
      {forks.map((link) => (
        <SessionLink key={link.sessionId} label={madeWords(link)} sessionId={link.sessionId} />
      ))}
    </YStack>
  );
}
