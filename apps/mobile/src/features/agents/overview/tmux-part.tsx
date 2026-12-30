import { t } from '@lingui/core/macro';
import { Reveal, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { WatchOffer } from '@/features/terminals/watch/watch-offer';
import { storage, storageKeys } from '@/storage/storage';

import { useComputers } from '../use-computers';

import { CardRow } from './card-row';
import type { TmuxAgent } from './tmux-agents';
import { TmuxAgentCard } from './tmux-agent-card';

type TmuxPartProps = {
  readonly rows: readonly (readonly TmuxAgent[])[];
  readonly watched: readonly string[];
  readonly isAlone: boolean;
  readonly columns: number;
  readonly now: number;
};

export function TmuxPart({ rows, watched, isAlone, columns, now }: TmuxPartProps) {
  const computers = useComputers();
  const [chosen, setChosen] = useState(() => storage.getBoolean(storageKeys.agentsInTmuxOpen));
  const open = chosen ?? isAlone;
  const count = rows.flat().length;
  const title = t`In tmux`;
  const toggle = (next: boolean) => {
    storage.set(storageKeys.agentsInTmuxOpen, next);
    setChosen(next);
  };
  return (
    <YStack mt="$2">
      <FoldHead open={open} name={`${title}, ${count}`} onToggle={toggle}>
        <XStack gap="$2">
          <Text fontSize="$1" fontWeight="500" color="$textFaint">
            {title}
          </Text>
          <Text fontSize="$1" color="$textFaint">
            {count}
          </Text>
        </XStack>
      </FoldHead>
      <Reveal open={open} follows>
        <YStack gap="$1" pt="$1">
          <YStack px="$2">
            <Text fontSize="$2" color="$textMuted">
              {t`Started on the computer, not by tsynapse.`}
            </Text>
            <WatchOffer nodeIds={watched} />
          </YStack>
          {rows.map((items) => (
            <CardRow key={items.map(({ key }) => key).join()} columns={columns}>
              {items.map((item) => (
                <TmuxAgentCard
                  key={item.key}
                  item={item}
                  computer={computers.nameOf(item.session.nodeId)}
                  now={now}
                />
              ))}
            </CardRow>
          ))}
        </YStack>
      </Reveal>
    </YStack>
  );
}
