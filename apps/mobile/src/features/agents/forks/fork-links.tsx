import type { AgentForkLink, AgentSession } from '@tsynapse/api';
import { ArrowUpLeft, ArrowUpRight } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { openConversation, openSession } from '../open-agent';
import { SessionLink } from '../session-link';
import { revealHidden } from '../text/plain-text';

const originWords = ({ title }: AgentForkLink) => `Goes on from “${revealHidden(title)}”`;

const judgedWords = ({ title }: AgentForkLink) => `Second opinion on “${revealHidden(title)}”`;

const madeWords = ({ title }: AgentForkLink) => `Went on in “${revealHidden(title)}”`;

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

export function ForkOrigin({ session }: SessionProps) {
  const { nodeId, forkedFrom, conversationFrom } = session;
  if (conversationFrom) {
    return (
      <OutlinedLink icon={ArrowUpLeft} onPress={() => openConversation(nodeId, conversationFrom)}>
        Goes on from a conversation on this computer
      </OutlinedLink>
    );
  }
  if (!forkedFrom) return null;
  const { sessionId, sequence } = forkedFrom;
  return (
    <OutlinedLink icon={ArrowUpLeft} onPress={() => openSession(sessionId, sequence)}>
      {originWords(forkedFrom)}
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
