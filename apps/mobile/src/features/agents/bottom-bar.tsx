import { oneOff, scale, SmoothHeight } from '@tsynapse/ui';
import type { ComponentProps, ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';

import { MeasuredPage, useTallestBar } from './room-for-field';

const edge = scale.space[3];
const gap = scale.space[2];
const tallestAbove = oneOff(200, 'what is above the field scrolls before it takes a low phone');

const useRoomForSystemBar = () => Math.max(useSafeAreaInsets().bottom - edge, 0);

export const useBelowBar = () => edge + useRoomForSystemBar();

type PartsProps = { readonly children: ReactNode };

type PageProps = PartsProps & { readonly head?: ReactNode };

export function PageWithBar({ head, children }: PageProps) {
  return (
    <KeyboardFrame mayHide={useRoomForSystemBar()}>
      {head}
      <MeasuredPage>{children}</MeasuredPage>
    </KeyboardFrame>
  );
}

type AreaProps = Omit<ComponentProps<typeof GivingWay>, 'bg'>;

function Area({ children, ...givingWay }: AreaProps) {
  return (
    <GivingWay bg="$surface" {...givingWay}>
      <SmoothHeight keeps="bottom">
        <PageColumn kind="text" gap={gap}>
          <View />
          {children}
        </PageColumn>
      </SmoothHeight>
    </GivingWay>
  );
}

type BottomBarProps = PartsProps & {
  readonly above?: ReactNode;
  readonly urgent?: ReactNode;
  readonly leavesRoom?: boolean;
};

export function BottomBar({ above, urgent, leavesRoom = false, children }: BottomBarProps) {
  const below = useBelowBar();
  const tallest = useTallestBar();
  const parts = (
    <SmoothHeight keeps="bottom">
      <PageColumn kind="text" gap={gap} pt={gap} pb={below}>
        {children}
      </PageColumn>
    </SmoothHeight>
  );
  return (
    <>
      <View
        height={edge - gap}
        shrink={0}
        bg="$surface"
        borderTopWidth="$line.hairline"
        borderColor="$borderColor"
      />
      {above === undefined ? null : <Area tallest={tallestAbove}>{above}</Area>}
      {urgent === undefined ? null : <Area when="late">{urgent}</Area>}
      {leavesRoom ? (
        <GivingWay when="never" tallest={tallest} bg="$surface">
          {parts}
        </GivingWay>
      ) : (
        <YStack shrink={0} bg="$surface" overflow="hidden">
          {parts}
        </YStack>
      )}
    </>
  );
}
