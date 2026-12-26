import { SmoothHeight } from '@tsynapse/ui';
import type { ComponentProps, ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { PageTitle } from '@/navigation/details/page-title';

import { MeasuredPage } from './room-for-field';

const edge = 12;
const gap = 8;
const tallestAbove = 200;

const useRoomForSystemBar = () => Math.max(useSafeAreaInsets().bottom - edge, 0);

export const useBelowBar = () => edge + useRoomForSystemBar();

type PartsProps = { readonly children: ReactNode };

type PageProps = PartsProps & { readonly title?: string };

export function PageWithBar({ title, children }: PageProps) {
  return (
    <KeyboardFrame mayHide={useRoomForSystemBar()}>
      {title === undefined ? null : <PageTitle>{title}</PageTitle>}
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

type BottomBarProps = PartsProps & { readonly urgent?: ReactNode; readonly above?: ReactNode };

export function BottomBar({ urgent, above, children }: BottomBarProps) {
  const below = useBelowBar();
  return (
    <>
      <View
        height={edge - gap}
        shrink={0}
        bg="$surface"
        borderTopWidth={1}
        borderColor="$borderColor"
      />
      {urgent === undefined ? null : <Area when="late">{urgent}</Area>}
      {above === undefined ? null : <Area tallest={tallestAbove}>{above}</Area>}
      <YStack shrink={0} bg="$surface" overflow="hidden">
        <SmoothHeight keeps="bottom">
          <PageColumn kind="text" gap={gap} pt={gap} pb={below}>
            {children}
          </PageColumn>
        </SmoothHeight>
      </YStack>
    </>
  );
}
