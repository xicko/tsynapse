import { BottomSheet } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { openSheet } from '@/sheets/open-sheet';

import { explained, type Topic } from './facts';

const sheetId = 'explained-sheet';

type Explained = { readonly title: string; readonly topic: Topic };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'explained-sheet': SheetDefinition<{ payload: Explained }>;
  }
}

export const explains =
  (topic: Topic) =>
  (title: string): void =>
    void openSheet(sheetId, { title, topic });

function Fact({ children }: { readonly children: string }) {
  return (
    <XStack role="listitem" gap="$3">
      <Text aria-hidden color="$textMuted">
        •
      </Text>
      <Text shrink={1} fontSize="$3">
        {children}
      </Text>
    </XStack>
  );
}

export function ExplainedSheet({ payload }: SheetProps<'explained-sheet'>) {
  if (!payload) return null;
  return (
    <BottomSheet id={sheetId} title={payload.title}>
      <SheetScroll>
        <YStack role="list" gap="$3">
          {explained[payload.topic].map((fact) => (
            <Fact key={fact}>{fact}</Fact>
          ))}
        </YStack>
      </SheetScroll>
    </BottomSheet>
  );
}
