import type { AgentSession } from '@tsynapse/api';
import { Button, FieldNote, Reveal } from '@tsynapse/ui';
import { Segments } from '@tsynapse/ui/choices/segments';
import { View, XStack, YStack } from 'tamagui';

import { isInTurn } from '../live/in-turn';
import { isOffered, useSessionProvider } from '../use-providers';

import { useWhenStore, type When } from './when-store';

const choices: readonly { readonly value: When; readonly label: string }[] = [
  { value: 'now', label: 'Now' },
  { value: 'after_turn', label: 'After this turn' },
];

export function useWhen(session: AgentSession) {
  const provider = useSessionProvider(session);
  const wanted = useWhenStore((state) => state.wanted);
  const choose = useWhenStore((state) => state.choose);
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
    ? `This goes into the running turn. Update tsynapse on ${computer} to queue messages.`
    : undefined;
  return (
    <Reveal open={inTurn && hasMessage} follows inGap="$2">
      <YStack gap="$2">
        <XStack gap="$2">
          <View flex={2}>
            <Segments
              label="When the agent gets the message"
              choices={choices}
              selected={when}
              onSelect={choose}
            />
          </View>
          <Button
            aria-label="Send later"
            flex={1}
            height="auto"
            minH="$8"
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
