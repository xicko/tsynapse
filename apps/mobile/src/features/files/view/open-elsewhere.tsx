import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';
import { ExternalLink } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { WideButton } from '@/components/wide-button';

import { openOnHub, type Outcome } from '../transfers/download-deeds';
import { OutcomeLine } from '../transfers/outcome-line';
import { useViewOfFile, type Viewed } from './viewed';

const places = {
  row: { self: 'flex-start' },
  column: { self: 'stretch' },
  middle: { self: 'stretch', items: 'center' },
} as const;

type InPlace = { readonly place: keyof typeof places };
type OpenElsewhereProps = InPlace & { readonly file: HubFile };
type OpenViewedProps = InPlace & { readonly viewed: Viewed };

export function OpenViewedElsewhere({ viewed, place }: OpenViewedProps) {
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>();
  const { kind, viewType, name, address } = viewed;
  const { transfers } = tsynapseNative;
  if (!transfers || !viewType || !kind || kind === 'text') return null;

  const open = async () => {
    setBusy(true);
    setOutcome(undefined);
    setOutcome(await openOnHub(transfers, { address, viewType, name }));
    setBusy(false);
  };
  return (
    <YStack {...places[place]}>
      <WideButton
        icon={ExternalLink}
        disabled={busy}
        onPress={() => void open()}
      >{t`Open in another app`}</WideButton>
      <OutcomeLine outcome={outcome} centered={place === 'middle'} />
    </YStack>
  );
}

export function OpenElsewhere({ file, place }: OpenElsewhereProps) {
  return <OpenViewedElsewhere viewed={useViewOfFile(file)} place={place} />;
}
