import { t } from '@lingui/core/macro';
import type { FoundFile, Node } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import { BottomSheet, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { Fact } from '@/components/facts';
import { WideButton } from '@/components/wide-button';
import { openSheet } from '@/sheets/open-sheet';
import { fullTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { formatBytes } from '../file-facts';
import { FileRow } from '../file-row';

import { nameOf } from './search-words';
import { useFoundFileMenu } from './use-found-file-menu';

const sheetId = 'found-file-sheet';

type Found = {
  readonly file: FoundFile;
  readonly node: Pick<Node, 'id' | 'displayName'>;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'found-file-sheet': SheetDefinition<{ payload: Found }>;
  }
}

export const openFoundFile = (found: Found) => void openSheet(sheetId, found);

function FoundFileDetails({ file, node }: Found) {
  const now = useNow();
  const actions = useFoundFileMenu(node)(file);
  const { path, isFolder, sizeBytes, changedAt } = file;
  const run = async (action: () => void) => {
    await SheetManager.hide(sheetId);
    action();
  };
  return (
    <YStack gap="$4" pb="$2">
      <FileRow
        name={nameOf(file)}
        icon={isFolder ? Folder : undefined}
        detail={isFolder ? t`Folder` : sizeBytes === undefined ? '' : formatBytes(sizeBytes)}
        whole
      />
      <YStack gap="$3">
        {actions.map(({ name, label, icon, blocked, run: action }) => (
          <YStack key={name} gap="$1">
            <WideButton
              icon={icon}
              disabled={blocked !== undefined}
              onPress={() => void run(action)}
            >
              {label}
            </WideButton>
            {blocked ? (
              <Text px="$1" fontSize="$2" color="$textMuted">
                {`${blocked}.`}
              </Text>
            ) : null}
          </YStack>
        ))}
      </YStack>
      <Fact label={t`On`} icon="computer">
        {node.displayName}
      </Fact>
      <Fact label={t`Path`} icon="folder" code>
        {path}
      </Fact>
      <Fact label={t`Changed`} icon="changed">
        {changedAt && `${fullTime(changedAt, now)} (${timeAgo(changedAt, now)})`}
      </Fact>
    </YStack>
  );
}

export function FoundFileSheet({ payload }: SheetProps<'found-file-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={payload?.file.isFolder ? t`Folder` : t`File`}>
      {payload ? <FoundFileDetails {...payload} /> : null}
    </BottomSheet>
  );
}
