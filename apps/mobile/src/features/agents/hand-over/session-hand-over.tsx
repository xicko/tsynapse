import type { AgentSession } from '@tsynapse/api';
import { ArrowRight } from '@tamagui/lucide-icons';
import { Button, ChoiceGroup, Reveal } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import { providerName } from '../names';
import { openSession } from '../open-agent';

import { useSessionRule } from './hand-over-queries';
import { handOverChoices, usualWords, type HandOverChoice } from './hand-over-words';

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
          hint={
            choice === 'default'
              ? usualWords(rule)
              : 'At most 3 times a day for one task, and never two agents at once.'
          }
        />
      ) : null}
    </Reveal>
  );
}

type LinkProps = { readonly label: string; readonly sessionId: string };

function SharedLink({ label, sessionId }: LinkProps) {
  return (
    <Button
      look="ghost"
      height="auto"
      minH={44}
      px="$2"
      justify="flex-start"
      onPress={() => openSession(sessionId)}
      aria-label={label}
    >
      <XStack flex={1} minW={0} items="center" gap="$2">
        <Text grow={1} shrink={1} flexBasis={0} minW={0} text="left" fontSize="$2" color="$color">
          {label}
        </Text>
        <ArrowRight size={16} color="$textMuted" />
      </XStack>
    </Button>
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
      {toId ? <SharedLink label={wordsOf(session)} sessionId={toId} /> : null}
      {fromId ? (
        <SharedLink
          label={`Took over from ${fromProvider ? providerName(fromProvider) : 'another agent'}`}
          sessionId={fromId}
        />
      ) : null}
    </Reveal>
  );
}
