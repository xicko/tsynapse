import type { AgentChange } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { memo } from 'react';
import { ScrollView } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

import { PlainText } from '../../text/plain-text-view';
import { useShare } from '../../text/use-share';

import { diffRuns, firstRuns, type DiffRun, type DiffRunKind } from './diff-runs';

const linesAtOnce = 80;
const inside = { flexGrow: 1 } as const;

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

function countedLines(count: number, change: string): string {
  return `${count.toLocaleString('en')} ${count === 1 ? 'line' : 'lines'} ${change}`;
}

type LineCountsProps = Pick<AgentChange, 'added' | 'removed'>;

export function LineCounts({ added, removed }: LineCountsProps) {
  return (
    <XStack gap="$1.5">
      {added > 0 ? (
        <Text fontSize="$1" color="$infoText" aria-label={countedLines(added, 'added')}>
          {`+${added.toLocaleString('en')}`}
        </Text>
      ) : null}
      {removed > 0 ? (
        <Text fontSize="$1" color="$dangerText" aria-label={countedLines(removed, 'removed')}>
          {`−${removed.toLocaleString('en')}`}
        </Text>
      ) : null}
    </XStack>
  );
}

const kinds: Readonly<Record<AgentChange['kind'], string>> = {
  create: 'New file',
  change: 'Changed',
  delete: 'Deleted',
  move: 'Moved',
};

function linesText(lines: number): string {
  return `${lines.toLocaleString('en')} more ${lines === 1 ? 'line' : 'lines'}`;
}

type DiffViewProps = {
  readonly id: string;
  readonly change: AgentChange;
  readonly isOnlyOne: boolean;
};

export function DiffView({ id, change, isOnlyOne }: DiffViewProps) {
  const { kind, path, from, added, removed, diff = '', omitted = 0 } = change;
  const { shares, takeMore } = useShare(id);
  const { shown, left } = firstRuns(diff === '' ? [] : diffRuns(diff), linesAtOnce * shares);
  return (
    <YStack gap="$1.5">
      <XStack gap="$2" items="center">
        <Text fontSize="$1" color="$textMuted">
          {kinds[kind]}
        </Text>
        <PlainText code flex={1} minW={0} fontSize="$1" color="$color">
          {from ? `${from} → ${path}` : path}
        </PlainText>
        {isOnlyOne ? null : <LineCounts added={added} removed={removed} />}
      </XStack>
      {shown.length > 0 ? (
        <YStack rounded="$3" borderWidth={1} borderColor="$borderColor" overflow="hidden">
          <ScrollView horizontal contentContainerStyle={inside}>
            <YStack grow={1} pb="$1.5">
              {shown.map((run, index) => (
                <Run key={index} kind={run.kind} text={run.text} />
              ))}
            </YStack>
          </ScrollView>
        </YStack>
      ) : null}
      {left > 0 ? (
        <Button look="ghost" self="flex-start" px="$2" color="$textMuted" onPress={takeMore}>
          {`Show ${linesText(left)}`}
        </Button>
      ) : omitted > 0 ? (
        <Text fontSize="$1" color="$textMuted">
          {`${linesText(omitted)} in this change, which the computer did not send`}
        </Text>
      ) : null}
    </YStack>
  );
}
