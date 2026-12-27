import { t } from '@lingui/core/macro';
import type { AgentForkLink, AgentSession } from '@tsynapse/api';
import { ArrowUpLeft, ArrowUpRight } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { openConversation, openSession } from '../open-agent';
import { SessionLink } from '../session-link';

const originWords = ({ title }: AgentForkLink) => t`Continued from “${revealHidden(title)}”`;

const judgedWords = ({ title }: AgentForkLink) => t`Second opinion on “${revealHidden(title)}”`;

const madeWords = ({ title }: AgentForkLink) => t`Continued in “${revealHidden(title)}”`;

type OutlinedLinkProps = {
  readonly icon: typeof ArrowUpLeft;
  readonly onPress: () => void;
  readonly children: string;
};

function OutlinedLink({ icon, onPress, children }: OutlinedLinkProps) {
  return (
    <Button look="outline" icon={icon} color="$textMuted" onPress={onPress}>
      {children}
    </Button>
  );
}

export function ForksMade({ made }: { readonly made: readonly AgentForkLink[] }) {
  return (
    <Reveal open={made.length > 0} inGap="$3">
      <YStack items="flex-start" gap="$2">
        {made.map((link) => (
          <OutlinedLink
            key={link.sessionId}
            icon={ArrowUpRight}
            onPress={() => openSession(link.sessionId)}
          >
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
  const { nodeId, conversationFrom } = session;
  const origin = originOf(session);
  if (conversationFrom) {
    return (
      <OutlinedLink icon={ArrowUpLeft} onPress={() => openConversation(nodeId, conversationFrom)}>
        {t`Continued from a conversation on this computer`}
      </OutlinedLink>
    );
  }
  if (!origin) return null;
  return (
    <OutlinedLink icon={ArrowUpLeft} onPress={() => openSession(origin.sessionId, origin.sequence)}>
      {origin.label}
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
