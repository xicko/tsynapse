import type { ReactNode } from 'react';
import { View, YStack } from 'tamagui';

import { Name } from './name';
import { fromTheStart } from './pressable';
import { Problem } from './problem';
import { Reveal } from './reveal';
import { useLinesInRoom, type RowIcon } from './row-picture';
import { rowDetail, rowGap, rowTitle, textBeforeAnEnd } from './row-shape';
import { Text } from './text';

export type RowTextProps = {
  readonly title: string;
  readonly titleLines?: number | undefined;
  readonly detail?: string | undefined;
  readonly detailId?: string;
  readonly detailLines?: number | undefined;
  readonly problem?: string | undefined;
  readonly danger?: boolean;
  readonly beforeAnEnd?: boolean;
  readonly icon?: RowIcon | undefined;
  readonly children?: ReactNode;
};

export function RowText({
  title,
  titleLines,
  detail,
  detailId,
  detailLines,
  problem,
  danger = false,
  beforeAnEnd = false,
  icon,
  children,
}: RowTextProps) {
  const place = useLinesInRoom(title, icon);
  return (
    <YStack {...(beforeAnEnd ? textBeforeAnEnd() : { flex: 1, minW: 0 })} gap={rowGap}>
      <View ref={place}>
        <Name
          {...fromTheStart}
          {...rowTitle}
          color={danger ? '$dangerText' : '$color'}
          lines={titleLines}
        >
          {title}
        </Name>
      </View>
      <Reveal open={Boolean(problem)} inGap={rowGap}>
        <Problem lasts {...fromTheStart} numberOfLines={2}>
          {problem}
        </Problem>
      </Reveal>
      <Reveal open={Boolean(detail)} inGap={rowGap}>
        <Text
          {...(detailId ? { id: detailId } : {})}
          {...fromTheStart}
          {...rowDetail}
          color="$textMuted"
          {...(detailLines ? { numberOfLines: detailLines } : {})}
        >
          {detail}
        </Text>
      </Reveal>
      {children}
    </YStack>
  );
}
