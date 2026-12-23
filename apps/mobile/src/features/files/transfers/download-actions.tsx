import { Button, Reveal } from '@tsynapse/ui';
import { ExternalLink, FolderDown, Share2 } from '@tamagui/lucide-icons';
import { useState, type ComponentProps } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { downloadStore } from '../on-device/downloads';
import { isSaved, type DownloadRecord, type Transfer } from './transfer';

type Outcome = { readonly text: string; readonly failed: boolean };
type Action = (download: DownloadRecord) => Promise<Outcome | undefined>;

const failure = (text: string): Outcome => ({ text, failed: true });

function reasonOf(error: unknown): string | undefined {
  const code = error instanceof Error && 'code' in error ? error.code : undefined;
  if (code === 'ERR_FILE_MISSING') return 'The file is no longer on this phone.';
  if (code === 'ERR_NO_APP') return 'No app on this phone opens this file.';
  return undefined;
}

const open: Action = async (download) => {
  try {
    await downloadStore?.open(download);
    return undefined;
  } catch (error) {
    return failure(reasonOf(error) ?? 'The file could not be opened.');
  }
};

const saveToFolder: Action = async (download) => {
  try {
    const outcome = await downloadStore?.saveToFolder?.(download);
    if (outcome === 'saved') return { text: 'Saved to the folder.', failed: false };
    if (outcome === 'exists') return failure('That folder already has a file with this name.');
    return undefined;
  } catch {
    return failure('That folder did not take the file, or it is full.');
  }
};

const share: Action = async (download) => {
  try {
    await downloadStore?.share(download);
    return undefined;
  } catch (error) {
    return failure(reasonOf(error) ?? 'The file could not be shared.');
  }
};

type ActionButtonProps = {
  readonly icon: ComponentProps<typeof Button>['icon'];
  readonly text: string;
  readonly label: string;
  readonly disabled: boolean;
  readonly onPress: () => void;
};

function ActionButton({ text, label, ...button }: ActionButtonProps) {
  return (
    <Button grow={1} px="$2" aria-label={label} {...button}>
      {text}
    </Button>
  );
}

export function DownloadActions({ transfer }: { readonly transfer: Transfer }) {
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>();
  const { record } = transfer;
  if (record.kind !== 'download') return null;
  const { name } = record;
  const saved = isSaved(transfer);

  const act = async (action: Action) => {
    setBusy(true);
    setOutcome(undefined);
    setOutcome(await action(record));
    setBusy(false);
  };
  return (
    <YStack gap="$3">
      <XStack gap="$2" flexWrap="wrap">
        {saved ? (
          <ActionButton
            icon={ExternalLink}
            text="Open"
            label={`Open ${name}`}
            disabled={busy}
            onPress={() => void act(open)}
          />
        ) : null}
        <ActionButton
          icon={Share2}
          text={saved ? 'Share' : 'Open or share'}
          label={`${saved ? 'Share' : 'Open or share'} ${name}`}
          disabled={busy}
          onPress={() => void act(share)}
        />
        {downloadStore?.saveToFolder ? (
          <ActionButton
            icon={FolderDown}
            text={saved ? 'Save somewhere else' : 'Save to a folder'}
            label={`Save ${name} ${saved ? 'somewhere else' : 'to a folder'}`}
            disabled={busy}
            onPress={() => void act(saveToFolder)}
          />
        ) : null}
      </XStack>
      <Reveal open={outcome !== undefined} inGap="$3">
        <Text
          role={outcome?.failed ? 'alert' : 'status'}
          fontSize="$3"
          color={outcome?.failed ? '$dangerText' : '$textMuted'}
        >
          {outcome?.text}
        </Text>
      </Reveal>
    </YStack>
  );
}
