import type { AgentSession } from '@tsynapse/api';
import { Button, FieldNote, Reveal } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { isInTurn } from '../live/in-turn';
import { isOffered, useSessionProvider } from '../use-providers';

import { useWhenStore, type When } from './when-store';

const choices: readonly { readonly value: When; readonly label: string }[] = [
  { value: 'now', label: 'Now' },
  { value: 'after_turn', label: 'After this turn' },
];

export function useWhen(session: AgentSession) {
  const provider = useSessionProvider(session);
  const { wanted, choose } = useWhenStore();
  const inTurn = isInTurn(session);
  const isOutdated = provider !== undefined && !isOffered(provider, 'queue');
  const when: When = inTurn && !isOutdated ? wanted : 'now';
  return { when, choose, inTurn, lacksQueue: inTurn && isOutdated && wanted === 'after_turn' };
}

type WhenChoiceProps = {
  readonly hasMessage: boolean;
  readonly computer: string;
  readonly onLater: () => void;
  readonly choice: ReturnType<typeof useWhen>;
};

export function WhenChoice({ hasMessage, computer, choice, onLater }: WhenChoiceProps) {
  const { when, choose, inTurn, lacksQueue } = choice;
  const hint = lacksQueue
    ? `${computer} runs an older version of tsyn, so a message always goes into the running turn. Update it to queue messages.`
    : undefined;
  return (
    <Reveal open={inTurn && hasMessage} follows inGap="$2">
      <YStack gap="$2" role="radiogroup" aria-label="When the agent gets the message">
        <XStack gap="$2">
          {choices.map(({ value, label }) => (
            <Button
              key={value}
              role="radio"
              aria-checked={when === value}
              aria-label={label}
              look={when === value ? 'selected' : 'secondary'}
              flex={1}
              height={44}
              px="$2"
              onPress={() => choose(value)}
            >
              {label}
            </Button>
          ))}
          <Button
            aria-label="Send later"
            flex={1}
            height={44}
            px="$2"
            aria-haspopup="dialog"
            onPress={onLater}
          >
            Later…
          </Button>
        </XStack>
        <FieldNote hint={hint} />
      </YStack>
    </Reveal>
  );
}
