import { Text, XStack, YStack } from 'tamagui';

import { useProblem } from '@/queries/use-problem';

import { formatBytes, percentOf } from './file-facts';
import { useFileSpace } from './files-queries';
import { ProgressBar } from './progress-bar';

export function FileSpace() {
  const { data, error } = useFileSpace();
  const problem = useProblem(error);
  if (!data) {
    return (
      <Text fontSize="$2" color="$textMuted">
        {problem ? 'The free space on the hub is unknown.' : 'Reading the free space on the hub…'}
      </Text>
    );
  }
  const { usedBytes, availableBytes, totalBytes, unfinishedBytes } = data;
  const unfinished = unfinishedBytes ? ` · Unfinished: ${formatBytes(unfinishedBytes)}` : '';
  const percent = percentOf(totalBytes - availableBytes, totalBytes);
  return (
    <YStack gap="$2">
      <XStack flexWrap="wrap" justify="space-between" columnGap="$3">
        <Text fontSize="$2" color="$textMuted">
          {`${formatBytes(availableBytes)} free of ${formatBytes(totalBytes)}`}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {`Files: ${formatBytes(usedBytes)}${unfinished}`}
        </Text>
      </XStack>
      <ProgressBar label="Used space on the hub" percent={percent} quiet />
    </YStack>
  );
}
