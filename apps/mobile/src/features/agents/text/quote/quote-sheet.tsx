import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { useMemo } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { addToDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { openSheet } from '@/sheets/open-sheet';

import { revealHidden } from '../plain-text';

import { asQuote, quotablePartsOf } from './quotable';

const sheetId = 'quote-sheet';
const mostParts = 200;
const longestShown = 400;

type QuoteRequest = { readonly answer: string; readonly draftName: string };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'quote-sheet': SheetDefinition<{ payload: QuoteRequest }>;
  }
}

export function openQuote(request: QuoteRequest) {
  void openSheet(sheetId, request);
}

function QuoteParts({ answer, draftName }: QuoteRequest) {
  const { hubUrl } = useHub();
  const parts = useMemo(() => quotablePartsOf(answer), [answer]);
  return (
    <SheetScroll>
      <Text px="$1" fontSize="$2" color="$textMuted">
        One press puts a part into the message field.
      </Text>
      <Group>
        {parts.slice(0, mostParts).map(({ key, source, shown }) => (
          <Row
            key={key}
            title={revealHidden(shown.slice(0, longestShown))}
            titleLines={3}
            onPress={() => {
              addToDraft(hubUrl, draftName, asQuote(source));
              void SheetManager.hide(sheetId);
            }}
          />
        ))}
      </Group>
      {parts.length > mostParts ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {`Only the first ${mostParts} parts are listed. Copy the answer to take a later one.`}
        </Text>
      ) : null}
    </SheetScroll>
  );
}

export function QuoteSheet({ payload }: SheetProps<'quote-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="Quote a part">
      {payload ? <QuoteParts {...payload} /> : null}
    </BottomSheet>
  );
}
