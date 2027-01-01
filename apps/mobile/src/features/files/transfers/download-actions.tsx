import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { ExternalLink, FolderDown, Share2 } from '@tamagui/lucide-icons';
import { useState, type ComponentProps } from 'react';
import { XStack, YStack } from 'tamagui';

import { downloadStore } from '../on-device/downloads';
import { isSaved, type Transfer } from './transfer';
import {
  openDownload,
  saveDownload,
  shareDownload,
  type Action,
  type Outcome,
} from './download-deeds';
import { OutcomeLine } from './outcome-line';

type ActionButtonProps = {
  readonly icon: ComponentProps<typeof Button>['icon'];
  readonly text: string;
  readonly label: string;
  readonly disabled: boolean;
  readonly onPress: () => void;
};

function ActionButton({ text, label, ...button }: ActionButtonProps) {
  return (
    <Button look="outline" grow={1} px="$2" aria-label={label} {...button}>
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
            text={opensHere ? t`Open in another app` : t`Open`}
            label={opensHere ? t`Open ${name} in another app` : t`Open ${name}`}
            disabled={busy}
            onPress={() => void act(openDownload)}
          />
        ) : null}
        <ActionButton
          icon={Share2}
          text={saved ? t`Share` : t`Open or share`}
          label={saved ? t`Share ${name}` : t`Open or share ${name}`}
          disabled={busy}
          onPress={() => void act(shareDownload)}
        />
        {downloadStore?.saveToFolder ? (
          <ActionButton
            icon={FolderDown}
            text={saved ? t`Save somewhere else` : t`Save to a folder`}
            label={saved ? t`Save ${name} somewhere else` : t`Save ${name} to a folder`}
            disabled={busy}
            onPress={() => void act(saveDownload)}
          />
        ) : null}
      </XStack>
      <OutcomeLine outcome={outcome} />
    </YStack>
  );
}
