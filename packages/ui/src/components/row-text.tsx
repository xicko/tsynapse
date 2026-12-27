import type { ReactNode } from 'react';
import { View, YStack } from 'tamagui';

import { Name } from './name';
import { fromTheStart } from './pressable';
import { Problem } from './problem';
import { Reveal } from './reveal';
import { useTitleInRoom } from './row-picture';
import { rowDetail, rowGap, rowTitle, textBeforeAnEnd } from './row-shape';
import { Text } from './text';

export type RowTextProps = {
  readonly title: string;
  readonly titleLines?: number | undefined;
  readonly detail?: string | undefined;
  readonly detailLines?: number | undefined;
  readonly problem?: string | undefined;
  readonly danger?: boolean;
  readonly beforeAnEnd?: boolean;
  readonly hasPicture?: boolean;
  readonly children?: ReactNode;
};

export function RowText({
  title,
  titleLines,
  detail,
  detailLines,
  problem,
  danger = false,
  beforeAnEnd = false,
  hasPicture = false,
  children,
}: RowTextProps) {
  const place = useTitleInRoom(title, hasPicture);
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
