import { t } from '@lingui/core/macro';
import { faded, focusRingOutside, ProgressBar, reachable, scale, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { useProblem } from '@/queries/use-problem';

import { formatBytes, percentOf } from './file-facts';
import { useFileSpace } from './files-queries';

const pressed = {
  hoverStyle: { opacity: faded.hovered },
  pressStyle: { opacity: faded.pressed },
  focusVisibleStyle: focusRingOutside,
} as const;

const textHeight = scale.size[6];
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
              ? t`The free space on the hub is unknown.`
              : t`Reading the free space on the hub…`}
          </Text>
        </XStack>
        <ProgressBar label={t`Used space on the hub`} percent={0} tone="quiet" thin />
      </YStack>
    );
  }
  const { usedBytes, availableBytes, totalBytes, unfinishedBytes } = data;
  const percent = percentOf(totalBytes - availableBytes, totalBytes);
  const files = formatBytes(usedBytes);
  const used = unfinishedBytes
    ? t`Files: ${files} · Unfinished: ${{ unfinished: formatBytes(unfinishedBytes) }}`
    : t`Files: ${files}`;
  const [available, total] = [formatBytes(availableBytes), formatBytes(totalBytes)];
  const free = t`${available} free of ${total}`;
  return (
    <YStack>
      <XStack
        {...reachable}
        {...pressed}
        role="button"
        aria-label={t`${free}. ${used}. Show the largest first`}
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
      <ProgressBar label={t`Used space on the hub`} percent={percent} tone="used" thin />
    </YStack>
  );
}
