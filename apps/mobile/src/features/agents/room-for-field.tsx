import { scale } from '@tsynapse/ui';
import { createContext, use, useState, type ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { useKeyboardShown } from '@/keyboard/keyboard-frame';

const linesAround = 168;
const oneLine = scale.size.true;
const lowPage = 500;
const roomToRead = 120;

const PageHeight = createContext(Infinity);
const IsLow = createContext(false);
const FieldHeight = createContext(Infinity);
const LineAbove = createContext(0);

export const usePageHeight = () => use(PageHeight);
export const useRoomForField = () => use(FieldHeight);
export const useTallestBar = () => Math.max(use(PageHeight) - roomToRead, roomToRead);

export function useIsLow(): boolean {
  const isLow = use(IsLow);
  return useKeyboardShown() || isLow;
}

type PartsProps = { readonly children: ReactNode };

export function MeasuredPage({ children }: PartsProps) {
  const [height, setHeight] = useState(Infinity);
  return (
    <View flex={1} onLayout={({ nativeEvent }) => setHeight(nativeEvent.layout.height)}>
      <PageHeight value={height}>
        <IsLow value={height < lowPage}>{children}</IsLow>
      </PageHeight>
    </View>
  );
}

type WithLineAboveProps = PartsProps & { readonly height: number };

export function WithLineAbove({ height, children }: WithLineAboveProps) {
  return <LineAbove value={height}>{children}</LineAbove>;
}

type FieldBelowProps = PartsProps & { readonly rows: ReactNode };

export function FieldBelow({ rows, children }: FieldBelowProps) {
  const page = use(PageHeight);
  const { fontScale } = useWindowDimensions();
  const [taken, setTaken] = useState(0);
  const room = page - use(LineAbove) - linesAround * Math.max(fontScale, 1);
  return (
    <>
      <GivingWay tallest={Math.max(room - oneLine, 0)}>
        <YStack
          gap="$2"
          px="$2"
          onLayout={({ nativeEvent }) => setTaken(nativeEvent.layout.height)}
        >
          <View />
          {rows}
        </YStack>
      </GivingWay>
      <FieldHeight value={Math.max(room - taken, oneLine)}>{children}</FieldHeight>
    </>
  );
}
