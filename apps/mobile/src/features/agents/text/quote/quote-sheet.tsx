import { t } from '@lingui/core/macro';
import { BottomSheet, Group, Row, Text, withoutPicture } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useMemo } from 'react';

import { revealHidden } from '@/components/plain-text';
import { addToDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { openSheet } from '@/sheets/open-sheet';

import { asQuote, quotablePartsOf } from './quotable';

const sheetId = 'quote-sheet';
const mostParts = 200;
const longestShown = 400;

type QuoteRequest = { readonly answer: string; readonly draftName: string };

declare module '@tsynapse/ui/sheets' {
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
    <>
      <Text px="$1" fontSize="$2" color="$textMuted">
        {t`One press puts a part into the message field.`}
      </Text>
      <Group>
        {parts.slice(0, mostParts).map(({ key, source, shown }) => (
          <Row
            key={key}
            title={revealHidden(shown.slice(0, longestShown))}
            titleLines={3}
            icon={withoutPicture('a part of the answer itself')}
            onPress={() => {
              addToDraft(hubUrl, draftName, asQuote(source));
              void SheetManager.hide(sheetId);
            }}
          />
        ))}
      </Group>
      {parts.length > mostParts ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {t`Only the first ${mostParts} parts are listed. Copy the answer to take a later one.`}
        </Text>
      ) : null}
    </>
  );
}

export function QuoteSheet({ payload }: SheetProps<'quote-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Quote a part`}>
      {payload ? <QuoteParts {...payload} /> : null}
    </BottomSheet>
  );
}
