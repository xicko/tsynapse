import type { File as HubFile } from '@tsynapse/api';
import { ExternalLink } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { useHubAddress } from '@/hub/use-hub-address';

import { openOnHub, type Outcome } from '../transfers/download-deeds';
import { OutcomeLine } from '../transfers/outcome-line';
import { viewAddress } from './addresses';
import { viewKindOf } from './view-kind';

const places = {
  row: { self: 'flex-start' },
  column: { self: 'stretch' },
  middle: { self: 'stretch', items: 'center' },
} as const;

type OpenElsewhereProps = { readonly file: HubFile; readonly place: keyof typeof places };

export function OpenElsewhere({ file, place }: OpenElsewhereProps) {
  const hubAddress = useHubAddress();
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>();
  const kind = viewKindOf(file);
  const { transfers } = tsynapseNative;
  if (!transfers || !file.viewType || !kind || kind === 'text') return null;

  const { id, name, viewType } = file;
  const open = async () => {
    setBusy(true);
    setOutcome(undefined);
    setOutcome(
      await openOnHub(transfers, { address: viewAddress(hubAddress, id), viewType, name }),
    );
    setBusy(false);
  };
  return (
    <YStack {...places[place]}>
      <Button justify="flex-start" icon={ExternalLink} disabled={busy} onPress={() => void open()}>
        Open in another app
      </Button>
      <OutcomeLine outcome={outcome} centered={place === 'middle'} />
    </YStack>
  );
}
