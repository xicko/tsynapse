import { t } from '@lingui/core/macro';
import type { AgentTurn } from '@tsynapse/api';
import { ChevronDown } from '@tamagui/lucide-icons';
import { Button, Reveal, showMenu, Text } from '@tsynapse/ui';
import { ToggleButton } from '@tsynapse/ui/choices/toggle-button';
import { XStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { hubTooOld } from '@/hub/needs-update';

import { whoIsOlder } from './change-queries';
import { rangeChoices, rangesTitle } from './range-choices';
import { nameOfRange } from './range-text';
import { everything, type Range } from './ranges';

type RangeBarProps = {
  readonly computer: string;
  readonly turns: readonly AgentTurn[];
  readonly isLoading: boolean;
  readonly problem: unknown;
  readonly range: Range;
  readonly lastLook: number | undefined;
  readonly onChoose: (range: Range) => void;
};

function olderText(problem: unknown, computer: string): string | undefined {
  switch (whoIsOlder(problem)) {
    case 'hub':
      return hubTooOld;
    case 'computer':
      return t`Update tsynapse on ${computer} to see the changes of a single turn.`;
    case undefined:
      return undefined;
  }
}

export function RangeBar(props: RangeBarProps) {
  const { computer, turns, isLoading, problem, range, lastLook, onChoose } = props;
  const older = olderText(problem, computer);
  const name = nameOfRange(range, turns, lastLook);
  const isNew = range.name === 'after' && range.turn === lastLook;
  return (
    <PageColumn kind="text">
      <Reveal open={turns.length > 0 || isLoading || older !== undefined}>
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
                height="$8"
                px="$3"
                justify="space-between"
                aria-label={t`Shown: ${name}. Choose other changes`}
                iconAfter={<ChevronDown size="$icon.standard" />}
                aria-haspopup="menu"
                disabled={turns.length === 0}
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
                <ToggleButton
                  label={t`New`}
                  name={t`Only what is new since you last looked`}
                  value={isNew}
                  onChange={(wanted) =>
                    onChoose(wanted ? { name: 'after', turn: lastLook } : everything)
                  }
                />
              )}
            </>
          )}
        </XStack>
      </Reveal>
    </PageColumn>
  );
}
