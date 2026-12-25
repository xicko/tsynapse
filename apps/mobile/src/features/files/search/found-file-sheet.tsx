import type { FoundFile, Node } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import { BottomSheet, Button } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { revealHidden } from '@/features/agents/text/plain-text';
import { fullTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { Fact } from '../fact';
import { formatBytes } from '../file-facts';
import { FileRow } from '../file-row';

import { nameOf } from './search-words';
import { useFoundFileMenu } from './use-found-file-menu';

const sheetId = 'found-file-sheet';

type Found = {
  readonly file: FoundFile;
  readonly node: Pick<Node, 'id' | 'displayName'>;
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'found-file-sheet': SheetDefinition<{ payload: Found }>;
  }
}

export const openFoundFile = (found: Found) => void SheetManager.show(sheetId, { payload: found });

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
        detail={isFolder ? 'Folder' : sizeBytes === undefined ? '' : formatBytes(sizeBytes)}
        whole
      />
      <YStack gap="$3">
        {actions.map(({ name, label, icon, blocked, run: action }) => (
          <YStack key={name} gap="$1">
            <Button
              justify="flex-start"
              icon={icon}
              disabled={blocked !== undefined}
              onPress={() => void run(action)}
            >
              {label}
            </Button>
            {blocked ? (
              <Text px="$1" fontSize="$2" color="$textMuted">
                {`${blocked}.`}
              </Text>
            ) : null}
          </YStack>
        ))}
      </YStack>
      <Fact label="On" value={node.displayName} />
      <Fact label="Path" value={revealHidden(path)} />
      <Fact
        label="Changed"
        value={changedAt && `${fullTime(changedAt, now)} (${timeAgo(changedAt, now)})`}
      />
    </YStack>
  );
}

export function FoundFileSheet({ payload }: SheetProps<'found-file-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={payload?.file.isFolder ? 'Folder' : 'File'}>
      <SheetScroll>{payload ? <FoundFileDetails {...payload} /> : null}</SheetScroll>
    </BottomSheet>
  );
}
