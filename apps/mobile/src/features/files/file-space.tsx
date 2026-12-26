import { ProgressBar } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { reachable } from '@/components/reachable';
import { useProblem } from '@/queries/use-problem';

import { formatBytes, percentOf } from './file-facts';
import { useFileSpace } from './files-queries';

const pressed = {
  hoverStyle: { opacity: 0.85 },
  pressStyle: { opacity: 0.7 },
  focusVisibleStyle: {
    outlineWidth: 2,
    outlineStyle: 'solid',
    outlineColor: '$accentText',
    outlineOffset: 2,
  },
} as const;

const textHeight = 28;
const toReachIt = { top: 8, bottom: 8 };

type FileSpaceProps = { readonly onPress: () => void };

export function FileSpace({ onPress }: FileSpaceProps) {
  const { data, error } = useFileSpace();
  const problem = useProblem(error);
  if (!data) {
    return (
      <YStack>
        <XStack minH={textHeight} items="center">
          <Text fontSize="$2" color="$textMuted">
            {problem
              ? 'The free space on the hub is unknown.'
              : 'Reading the free space on the hub…'}
          </Text>
        </XStack>
        <ProgressBar label="Used space on the hub" percent={0} tone="quiet" thin />
      </YStack>
    );
  }
  const { usedBytes, availableBytes, totalBytes, unfinishedBytes } = data;
  const unfinished = unfinishedBytes ? ` · Unfinished: ${formatBytes(unfinishedBytes)}` : '';
  const percent = percentOf(totalBytes - availableBytes, totalBytes);
  const used = `Files: ${formatBytes(usedBytes)}${unfinished}`;
  const free = `${formatBytes(availableBytes)} free of ${formatBytes(totalBytes)}`;
  return (
    <YStack>
      <XStack
        {...reachable}
        {...pressed}
        role="button"
        aria-label={`${free}. ${used}. Show the largest first`}
        flexWrap="wrap"
        items="center"
        justify="space-between"
        columnGap="$3"
        minH={textHeight}
        hitSlop={toReachIt}
        cursor="pointer"
        onPress={onPress}
      >
        <Text fontSize="$2" color="$textMuted">
          {free}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {used}
        </Text>
      </XStack>
      <ProgressBar label="Used space on the hub" percent={percent} tone="used" thin />
    </YStack>
  );
}
