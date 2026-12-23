import { Text, XStack, YStack } from 'tamagui';

import { reachable } from '@/components/reachable';
import { useProblem } from '@/queries/use-problem';

import { formatBytes, percentOf } from './file-facts';
import { useFileSpace } from './files-queries';
import { ProgressBar } from './progress-bar';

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

const spaceHeight = 54;

type FileSpaceProps = { readonly onPress: () => void };

export function FileSpace({ onPress }: FileSpaceProps) {
  const { data, error } = useFileSpace();
  const problem = useProblem(error);
  if (!data) {
    return (
      <XStack minH={spaceHeight} items="center">
        <Text fontSize="$2" color="$textMuted">
          {problem ? 'The free space on the hub is unknown.' : 'Reading the free space on the hub…'}
        </Text>
      </XStack>
    );
  }
  const { usedBytes, availableBytes, totalBytes, unfinishedBytes } = data;
  const unfinished = unfinishedBytes ? ` · Unfinished: ${formatBytes(unfinishedBytes)}` : '';
  const percent = percentOf(totalBytes - availableBytes, totalBytes);
  const used = `Files: ${formatBytes(usedBytes)}${unfinished}`;
  const free = `${formatBytes(availableBytes)} free of ${formatBytes(totalBytes)}`;
  return (
    <YStack gap="$1">
      <XStack
        {...reachable}
        {...pressed}
        role="button"
        aria-label={`${free}. ${used}. Show the largest first`}
        flexWrap="wrap"
        items="center"
        justify="space-between"
        columnGap="$3"
        minH={44}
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
      <ProgressBar label="Used space on the hub" percent={percent} quiet />
    </YStack>
  );
}
