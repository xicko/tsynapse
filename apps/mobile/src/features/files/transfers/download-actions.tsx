import { Button, Reveal } from '@tsynapse/ui';
import { ExternalLink, FolderDown, Share2 } from '@tamagui/lucide-icons';
import { useState, type ComponentProps } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { downloadStore } from '../on-device/downloads';
import { isSaved, type Transfer } from './transfer';
import {
  openDownload,
  saveDownload,
  shareDownload,
  type Action,
  type Outcome,
} from './download-deeds';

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

type DownloadActionsProps = { readonly transfer: Transfer; readonly opensHere?: boolean };

export function DownloadActions({ transfer, opensHere = false }: DownloadActionsProps) {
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
            text={opensHere ? 'Open in another app' : 'Open'}
            label={`Open ${name}${opensHere ? ' in another app' : ''}`}
            disabled={busy}
            onPress={() => void act(openDownload)}
          />
        ) : null}
        <ActionButton
          icon={Share2}
          text={saved ? 'Share' : 'Open or share'}
          label={`${saved ? 'Share' : 'Open or share'} ${name}`}
          disabled={busy}
          onPress={() => void act(shareDownload)}
        />
        {downloadStore?.saveToFolder ? (
          <ActionButton
            icon={FolderDown}
            text={saved ? 'Save somewhere else' : 'Save to a folder'}
            label={`Save ${name} ${saved ? 'somewhere else' : 'to a folder'}`}
            disabled={busy}
            onPress={() => void act(saveDownload)}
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
