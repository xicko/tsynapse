import { BottomSheet, Section } from '@tsynapse/ui';
import { useRef } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { openSheet } from '@/sheets/open-sheet';

import { usePageOffer } from './offer-page';
import { PageComputerRows } from './page-computer-rows';
import { usePageComputers } from './page-computers';

const sheetId = 'page-sheet';

type Links = { readonly links: readonly string[] };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'page-sheet': SheetDefinition<{ payload: Links }>;
  }
}

export function openPageSheet(links: readonly string[]): void {
  void openSheet(sheetId, { links });
}

function PageChoices({ links }: Links) {
  const computers = usePageComputers();
  const offer = usePageOffer();
  const chosen = useRef(false);
  const rowsFor = (link: string) => (
    <PageComputerRows
      computers={computers}
      onChoose={(computer) => {
        if (chosen.current) return;
        chosen.current = true;
        offer(link, computer);
        void SheetManager.hide(sheetId);
      }}
    />
  );
  const [first = ''] = links;
  if (links.length < 2) {
    return (
      <BottomSheet id={sheetId} title="Open on a computer" subtitle={first}>
        <SheetScroll>{rowsFor(first)}</SheetScroll>
      </BottomSheet>
    );
  }
  return (
    <BottomSheet id={sheetId} title="Open on a computer">
      <SheetScroll>
        <YStack gap="$4">
          {links.map((link) => (
            <Section key={link} label={new URL(link).host}>
              {rowsFor(link)}
            </Section>
          ))}
        </YStack>
      </SheetScroll>
    </BottomSheet>
  );
}

export function PageSheet({ payload }: SheetProps<'page-sheet'>) {
  return payload ? <PageChoices links={payload.links} /> : null;
}
