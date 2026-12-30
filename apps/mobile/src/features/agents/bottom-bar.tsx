import { growthOfLetters, oneOff, scale, SmoothHeight } from '@tsynapse/ui';
import type { ComponentProps, ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';

import { useFoldingHead } from './room/room-to-read';
import { useQuietSize } from './sessions/quiet-size';
import { MeasuredPage, useIsLow, useTallestBar, WithLineAbove } from './room-for-field';

const edge = scale.space[3];
const belowBox = scale.space[3.5] - edge;
const besideBox = { px: '$2.5' } as const;
const gap = scale.space[2];
const tallestAbove = oneOff(200, 'what is above the field scrolls before it takes a low phone');

const tallestOpened = oneOff(320, 'four addresses fit without scrolling');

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

type OnPageProps = { readonly onPage?: boolean };

const groundOf = (onPage: boolean) => (onPage ? {} : ({ bg: '$surface' } as const));

type AreaProps = Omit<ComponentProps<typeof GivingWay>, 'bg'> & Required<OnPageProps>;

function Area({ onPage, children, ...givingWay }: AreaProps) {
  return (
    <GivingWay {...groundOf(onPage)} {...givingWay}>
      <SmoothHeight keeps="bottom">
        <PageColumn kind="text" gap={gap}>
          <View />
          {children}
        </PageColumn>
      </SmoothHeight>
    </GivingWay>
  );
}

type AboveBarProps = OnPageProps & {
  readonly above?: ReactNode;
  readonly urgent?: ReactNode;
  readonly opened?: ReactNode;
};

export function AboveBar({ above, urgent, opened, onPage = false }: AboveBarProps) {
  const head = useFoldingHead();
  const isLow = useIsLow();
  return (
    <>
      {onPage ? null : (
        <View
          height={edge - gap}
          shrink={0}
          bg="$surface"
          borderTopWidth="$line.hairline"
          borderColor="$borderColor"
        />
      )}
      {above === undefined ? null : (
        <Area
          onPage={onPage}
          tallest={tallestAbove}
          least={isLow ? 0 : leastAbove()}
          onHidden={(height) => head?.hidden('above', height)}
        >
          {above}
        </Area>
      )}
      {urgent === undefined ? null : (
        <Area
          onPage={onPage}
          when="late"
          least={leastUrgent()}
          onHidden={(height) => head?.hidden('urgent', height)}
        >
          {urgent}
        </Area>
      )}
      {opened === undefined ? null : (
        <Area
          onPage={onPage}
          tallest={tallestOpened}
          least={leastAbove()}
          onHidden={(height) => head?.hidden('opened', height)}
        >
          {opened}
        </Area>
      )}
    </>
  );
}

type FieldBarProps = PartsProps &
  OnPageProps & { readonly leavesRoom?: boolean; readonly line?: ReactNode };

export function FieldBar({ leavesRoom = false, onPage = false, line, children }: FieldBarProps) {
  const { side, isDesk } = useQuietSize();
  const below = useBelowBar() + (onPage ? belowBox : 0);
  const tallest = useTallestBar();
  const parts = (
    <SmoothHeight keeps="bottom">
      <PageColumn
        kind="text"
        pt={line ? 0 : gap}
        pb={below}
        {...(onPage && !isDesk ? besideBox : {})}
      >
        {line}
        <WithLineAbove height={line ? side : 0}>
          <YStack gap={gap}>{children}</YStack>
        </WithLineAbove>
      </PageColumn>
    </SmoothHeight>
  );
  if (leavesRoom) {
    return (
      <GivingWay when="never" tallest={tallest} {...groundOf(onPage)}>
        {parts}
      </GivingWay>
    );
  }
  return (
    <YStack shrink={0} overflow="hidden" {...groundOf(onPage)}>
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
