import { plural, t } from '@lingui/core/macro';
import type { AgentChange } from '@tsynapse/api';
import { faded, reachable, Text } from '@tsynapse/ui';
import { Sideways } from '@tsynapse/ui/content/sideways';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { memo, useMemo } from 'react';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

import { showLines } from '../../text/more-words';
import { useShare } from '../../text/use-share';

import { diffRuns, firstRuns, type DiffRun, type DiffRunKind } from './diff-runs';
import { numberedLines, type NumberedLine } from './numbered-lines';

const linesAtOnce = 80;

const looks = {
  added: { bg: '$infoSurface', color: '$infoText' },
  removed: { bg: '$dangerSurface', color: '$dangerText' },
  same: { bg: '$surface', color: '$textMuted' },
  note: { bg: '$surface', color: '$textFaint' },
  place: { bg: '$field', color: '$textMuted' },
} as const satisfies Record<DiffRunKind, object>;

const Run = memo(function Run({ kind, text }: Pick<DiffRun, 'kind' | 'text'>) {
  const { bg, color } = looks[kind];
  const isCode = kind !== 'place' && kind !== 'note';
  return (
    <YStack bg={bg} px="$3" py={kind === 'place' ? '$1' : 0}>
      <PlainText code={isCode} fontSize="$1" lineHeight="$1" color={color}>
        {text}
      </PlainText>
    </YStack>
  );
});

type LineMark = 'picked' | 'commented' | undefined;

export type LinePicking = {
  readonly markOf: (line: NumberedLine) => LineMark;
  readonly onPick: (line: NumberedLine) => void;
};

type LineProps = {
  readonly line: NumberedLine;
  readonly mark: LineMark;
  readonly onPick: LinePicking['onPick'];
};

const marked = {
  picked: { bg: '$warningSurface', color: '$warningText' },
  commented: {},
} as const;

const Line = memo(
  function Line({ line, mark, onPick }: LineProps) {
    const { kind, text, place } = line;
    if (!place) return <Run kind={kind} text={text} />;
    const { bg, color } = { ...looks[kind], ...(mark ? marked[mark] : {}) };
    const number = place.line;
    return (
      <XStack
        role="button"
        {...reachable}
        aria-label={
          mark === 'commented'
            ? t`Comment on line ${number}: ${text}, has a comment`
            : t`Comment on line ${number}: ${text}`
        }
        bg={bg}
        pr="$3"
        py="$0.5"
        borderLeftWidth="$line.strong"
        borderColor={mark ? '$warningText' : 'transparent'}
        cursor="pointer"
        pressStyle={{ opacity: faded.pressed }}
        onPress={() => onPick(line)}
      >
        <Text minW="$7" px="$2" text="right" fontSize="$1" lineHeight="$1" color={color}>
          {number}
        </Text>
        <PlainText code select="none" fontSize="$1" lineHeight="$1" color={color}>
          {text}
        </PlainText>
      </XStack>
    );
  },
  (before, after) => before.line === after.line && before.mark === after.mark,
);

const addedLines = (lines: number) =>
  plural(lines, { one: '# line added', other: '# lines added' });
const removedLines = (lines: number) =>
  plural(lines, { one: '# line removed', other: '# lines removed' });

type LineCountsProps = Pick<AgentChange, 'added' | 'removed'>;

export const countsInWords = ({ added, removed }: LineCountsProps) =>
  [added > 0 ? addedLines(added) : '', removed > 0 ? removedLines(removed) : '']
    .filter(Boolean)
    .join(', ');

export function LineCounts({ added, removed }: LineCountsProps) {
  return (
    <XStack gap="$1.5">
      {added > 0 ? (
        <Text fontSize="$1" color="$infoText" aria-label={addedLines(added)}>
          {`+${added.toLocaleString('en')}`}
        </Text>
      ) : null}
      {removed > 0 ? (
        <Text fontSize="$1" color="$dangerText" aria-label={removedLines(removed)}>
          {`−${removed.toLocaleString('en')}`}
        </Text>
      ) : null}
    </XStack>
  );
}

const kinds: Readonly<Record<AgentChange['kind'], string>> = {
  create: t`New file`,
  change: t`Changed`,
  delete: t`Deleted`,
  move: t`Moved`,
};

const notSent = (lines: number) =>
  plural(lines, {
    one: '# more line in this change, which the computer did not send',
    other: '# more lines in this change, which the computer did not send',
  });

type DiffViewProps = {
  readonly id: string;
  readonly change: AgentChange;
  readonly isOnlyOne: boolean;
  readonly picking?: LinePicking;
};

export function DiffView({ id, change, isOnlyOne, picking }: DiffViewProps) {
  const { kind, path, from, added, removed, diff = '', omitted = 0 } = change;
  const { shares, takeMore } = useShare(id);
  const canPick = picking !== undefined;
  const all = useMemo(() => {
    if (diff === '') return [];
    return canPick ? numberedLines(diff) : diffRuns(diff);
  }, [diff, canPick]);
  const { shown, left } = firstRuns<DiffRun | NumberedLine>(all, linesAtOnce * shares);
  return (
    <YStack gap="$1.5">
      {picking && !from ? null : (
        <XStack gap="$2" items="center">
          <Text fontSize="$1" color="$textMuted">
            {kinds[kind]}
          </Text>
          <PlainText code flex={1} minW={0} fontSize="$1" color="$color">
            {from ? `${from} → ${path}` : path}
          </PlainText>
          {isOnlyOne ? null : <LineCounts added={added} removed={removed} />}
        </XStack>
      )}
      {shown.length > 0 ? (
        <YStack
          rounded="$3"
          borderWidth="$line.hairline"
          borderColor="$borderColor"
          overflow="hidden"
        >
          <Sideways label={path}>
            <YStack grow={1} pb="$1.5">
              {shown.map((run, index) =>
                picking && 'content' in run ? (
                  <Line key={index} line={run} mark={picking.markOf(run)} onPick={picking.onPick} />
                ) : (
                  <Run key={index} kind={run.kind} text={run.text} />
                ),
              )}
            </YStack>
          </Sideways>
        </YStack>
      ) : null}
      {left > 0 ? (
        <ShowMore quiet more={left} step={linesAtOnce} inWords={showLines} onPress={takeMore} />
      ) : omitted > 0 ? (
        <Text fontSize="$1" color="$textMuted">
          {notSent(omitted)}
        </Text>
      ) : null}
    </YStack>
  );
}
