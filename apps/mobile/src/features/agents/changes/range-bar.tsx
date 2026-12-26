import type { AgentTurn } from '@tsynapse/api';
import { ChevronDown } from '@tamagui/lucide-icons';
import { Button, Reveal, showMenu } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

import { whoIsOlder } from './change-queries';
import { rangeChoices, rangesTitle } from './range-choices';
import { nameOfRange } from './range-text';
import { everything, type Range } from './ranges';

type RangeBarProps = {
  readonly computer: string;
  readonly turns: readonly AgentTurn[];
  readonly problem: unknown;
  readonly range: Range;
  readonly lastLook: number | undefined;
  readonly onChoose: (range: Range) => void;
};

function olderText(problem: unknown, computer: string): string | undefined {
  switch (whoIsOlder(problem)) {
    case 'hub':
      return 'The hub is older than this app and cannot show the changes of a single turn. Update it.';
    case 'computer':
      return `${computer} runs an older version of tsyn, which cannot show the changes of a single turn. Update it.`;
    case undefined:
      return undefined;
  }
}

export function RangeBar(props: RangeBarProps) {
  const { computer, turns, problem, range, lastLook, onChoose } = props;
  const older = olderText(problem, computer);
  const name = nameOfRange(range, turns, lastLook);
  const isNew = range.name === 'after' && range.turn === lastLook;
  return (
    <PageColumn kind="text">
      <Reveal open={turns.length > 0 || older !== undefined}>
        <XStack pt="$3" gap="$2" items="center">
          {older ? (
            <Text flex={1} fontSize="$2" color="$textMuted">
              {older}
            </Text>
          ) : (
            <>
              <Button
                flex={1}
                minW={0}
                height={44}
                px="$3"
                justify="space-between"
                aria-label={`Shown: ${name}. Choose other changes`}
                iconAfter={<ChevronDown size={18} />}
                aria-haspopup="menu"
                onPress={(event) =>
                  showMenu(
                    rangesTitle,
                    rangeChoices({ turns, range, lastLook, now: Date.now(), onChoose }),
                    event,
                  )
                }
              >
                {name}
              </Button>
              {lastLook === undefined ? null : (
                <Button
                  look={isNew ? 'selected' : 'secondary'}
                  height={44}
                  px="$3"
                  aria-label="Only what is new since you last looked"
                  aria-pressed={isNew}
                  onPress={() => onChoose(isNew ? everything : { name: 'after', turn: lastLook })}
                >
                  New
                </Button>
              )}
            </>
          )}
        </XStack>
      </Reveal>
    </PageColumn>
  );
}
