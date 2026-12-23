import { Button } from '@tsynapse/ui';
import { FolderDown, Share2 } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Text, XStack } from 'tamagui';

import { downloadStore } from '../on-device/downloads';
import type { DownloadRecord, Transfer } from './transfer';

type Outcome = { readonly text: string; readonly failed: boolean };
type Action = (download: DownloadRecord) => Promise<Outcome | undefined>;

const failure = (text: string): Outcome => ({ text, failed: true });

const saveToFolder: Action = async ({ id, name }) => {
  try {
    const outcome = await downloadStore?.saveToFolder?.(id, name);
    if (outcome === 'saved') return { text: 'Saved to the folder.', failed: false };
    if (outcome === 'exists') return failure('That folder already has a file with this name.');
    return undefined;
  } catch {
    return failure('That folder did not take the file, or it is full.');
  }
};

const share: Action = async ({ id, name, mediaType }) => {
  try {
    await downloadStore?.share(id, name, mediaType);
    return undefined;
  } catch {
    return failure('The file could not be shared.');
  }
};

export function DownloadActions({ transfer: { record } }: { readonly transfer: Transfer }) {
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>();
  if (record.kind !== 'download') return null;

  const act = async (action: Action) => {
    setBusy(true);
    setOutcome(undefined);
    setOutcome(await action(record));
    setBusy(false);
  };
  return (
    <>
      <XStack gap="$2" flexWrap="wrap">
        {downloadStore?.saveToFolder ? (
          <Button
            grow={1}
            px="$2"
            icon={FolderDown}
            aria-label={`Save ${record.name} to a folder`}
            disabled={busy}
            onPress={() => void act(saveToFolder)}
          >
            Save to a folder
          </Button>
        ) : null}
        <Button
          grow={1}
          px="$2"
          icon={Share2}
          aria-label={`Open or share ${record.name}`}
          disabled={busy}
          onPress={() => void act(share)}
        >
          Open or share
        </Button>
      </XStack>
      {outcome ? (
        <Text
          role={outcome.failed ? 'alert' : 'status'}
          fontSize="$3"
          color={outcome.failed ? '$dangerText' : '$textMuted'}
        >
          {outcome.text}
        </Text>
      ) : null}
    </>
  );
}
