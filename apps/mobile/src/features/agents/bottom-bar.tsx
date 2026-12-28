import { growthOfLetters, oneOff, scale, SmoothHeight } from '@tsynapse/ui';
import type { ComponentProps, ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';

import { useFoldingHead } from './room/room-to-read';
import { MeasuredPage, useIsLow, useTallestBar } from './room-for-field';

const edge = scale.space[3];
const gap = scale.space[2];
const tallestAbove = oneOff(200, 'what is above the field scrolls before it takes a low phone');

const oneLineAndAHalf = 1.5 * scale.lineHeight[2];
const mostGrowth = 1.5;
const leastAbove = () => Math.max(oneLineAndAHalf * growthOfLetters(), scale.size.true);
const leastUrgent = () => scale.size.bar * Math.min(growthOfLetters(), mostGrowth);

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

type AboveBarProps = { readonly above?: ReactNode; readonly urgent?: ReactNode };

export function AboveBar({ above, urgent }: AboveBarProps) {
  const head = useFoldingHead();
  const isLow = useIsLow();
  return (
    <>
      <View
        height={edge - gap}
        shrink={0}
        bg="$surface"
        borderTopWidth="$line.hairline"
        borderColor="$borderColor"
      />
      {above === undefined ? null : (
        <Area
          tallest={tallestAbove}
          least={isLow ? 0 : leastAbove()}
          onHidden={(height) => head?.hidden('above', height)}
        >
          {above}
        </Area>
      )}
      {urgent === undefined ? null : (
        <Area
          when="late"
          least={leastUrgent()}
          onHidden={(height) => head?.hidden('urgent', height)}
        >
          {urgent}
        </Area>
      )}
    </>
  );
}

type FieldBarProps = PartsProps & { readonly leavesRoom?: boolean };

export function FieldBar({ leavesRoom = false, children }: FieldBarProps) {
  const below = useBelowBar();
  const tallest = useTallestBar();
  const parts = (
    <SmoothHeight keeps="bottom">
      <PageColumn kind="text" gap={gap} pt={gap} pb={below}>
        {children}
      </PageColumn>
    </SmoothHeight>
  );
  if (leavesRoom) {
    return (
      <GivingWay when="never" tallest={tallest} bg="$surface">
        {parts}
      </GivingWay>
    );
  }
  return (
    <YStack shrink={0} bg="$surface" overflow="hidden">
      {parts}
    </YStack>
  );
}

export function BottomBar({ above, urgent, ...field }: AboveBarProps & FieldBarProps) {
  return (
    <>
      <AboveBar above={above} urgent={urgent} />
      <FieldBar {...field} />
    </>
  );
}
