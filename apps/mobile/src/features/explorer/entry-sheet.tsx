import { t } from '@lingui/core/macro';
import { Copy, Folder, FolderOpen } from '@tamagui/lucide-icons';
import { BottomSheet, Button } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { Fact, Facts } from '@/components/facts';
import { QueryView } from '@/queries/query-view';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { FileRow } from '../files/file-row';

import { sizeOf } from './entry-text';
import { useEntry } from './explorer-queries';
import type { EntryDetails } from './provider';
import { opensAsFolder, type Spot } from './spot';

const sheetId = 'entry-sheet';

type Shown = { readonly spot: Spot; readonly onOpen?: (() => void) | undefined };
type DetailsProps = Pick<Shown, 'onOpen'> & { readonly entry: EntryDetails };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'entry-sheet': SheetDefinition<{ payload: Shown }>;
  }
}

function pathOn(folder: string, name: string): string {
  const separator = folder.includes('\\') ? '\\' : '/';
  return folder.endsWith(separator) ? `${folder}${name}` : `${folder}${separator}${name}`;
}

function Details({ entry, onOpen }: DetailsProps) {
  const now = useNow();
  const { name, folder, target, changedAt, createdAt, isReadOnly = false } = entry;
  return (
    <YStack gap="$4" pb="$2">
      <FileRow
        name={name}
        icon={opensAsFolder(entry) ? Folder : undefined}
        detail={sizeOf(entry) ?? ''}
        whole
      />
      {onOpen && opensAsFolder(entry) ? (
        <Button
          look="primary"
          icon={FolderOpen}
          onPress={() => void SheetManager.hide(sheetId).then(onOpen)}
        >{t`Open the folder`}</Button>
      ) : null}
      {folder === undefined ? null : (
        <Button
          icon={Copy}
          onPress={() => void copyText(pathOn(folder, name), t`Path`)}
        >{t`Copy path`}</Button>
      )}
      <Facts>
        <Fact label={t`Folder`} icon="folder">
          {folder}
        </Fact>
        <Fact label={t`Leads to`} icon="next">
          {target}
        </Fact>
        <Fact label={t`Changed`} icon="history">
          {changedAt && fullTime(changedAt, now)}
        </Fact>
        <Fact label={t`Created`} icon="added">
          {createdAt && fullTime(createdAt, now)}
        </Fact>
        <Fact label={t`Access`} icon="security">
          {isReadOnly ? t`Can only be read` : undefined}
        </Fact>
      </Facts>
    </YStack>
  );
}

function EntryOf({ spot, onOpen }: Shown) {
  return (
    <QueryView
      query={useEntry(spot)}
      fits="content"
      loading={t`Reading the details…`}
      failed={t`Could not read the details`}
      gone={{
        title: t`This file no longer exists`,
        message: t`It was renamed, moved or deleted.`,
      }}
    >
      {(entry) => <Details entry={entry} onOpen={onOpen} />}
    </QueryView>
  );
}

export function EntrySheet({ payload }: SheetProps<'entry-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Details`}>
      {payload ? <EntryOf {...payload} /> : null}
    </BottomSheet>
  );
}
