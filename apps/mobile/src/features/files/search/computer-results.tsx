import type { FoundFile, Node } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import { Group, Row, type MenuItem } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { ComputerAnswer } from '@/features/nodes/computer-answer';
import type { Answer } from '@/hub/unwrap';
import { useNow } from '@/time/use-now';

import { FileBadge, IconBadge } from '../file-badge';

import { openFoundFile } from './found-file-sheet';
import { useFileSearch } from './search-queries';
import { countOf, factsOf, howItWasSearched, nameOf } from './search-words';
import { useFoundFileMenu } from './use-found-file-menu';

const atFirst = 5;
const more = 50;

type Computer = Pick<Node, 'id' | 'displayName' | 'os'>;
type FoundFileRowProps = {
  readonly file: Answer<FoundFile>;
  readonly node: Computer;
  readonly actions: readonly MenuItem[];
};

function FoundFileRow({ file, node, actions }: FoundFileRowProps) {
  const name = nameOf(file);
  return (
    <Row
      title={name}
      titleLines={1}
      detail={factsOf(file, useNow())}
      leading={file.isFolder ? <IconBadge icon={Folder} /> : <FileBadge name={name} />}
      trailing={null}
      actions={actions}
      onPress={() => openFoundFile({ file, node })}
    />
  );
}

type FoundFilesProps = { readonly files: readonly Answer<FoundFile>[]; readonly node: Computer };

function FoundFiles({ files, node }: FoundFilesProps) {
  const [shown, setShown] = useState(atFirst);
  const menuOf = useFoundFileMenu(node);
  const hidden = files.length - shown;
  if (files.length === 0) return null;
  return (
    <YStack gap="$2">
      <Group>
        {files.slice(0, shown).map((file) => (
          <FoundFileRow key={file.path} file={file} node={node} actions={menuOf(file)} />
        ))}
      </Group>
      {hidden > 0 ? (
        <ShowMore
          more={hidden}
          step={more}
          of={node.displayName}
          onPress={() => setShown(shown + more)}
        />
      ) : null}
    </YStack>
  );
}

type ComputerResultsProps = { readonly node: Computer; readonly words: string };

export function FileQuestion({ node, words }: ComputerResultsProps) {
  useFileSearch(node.id, words);
  return null;
}

export function ComputerResults({ node, words }: ComputerResultsProps) {
  return (
    <ComputerAnswer
      node={node}
      query={useFileSearch(node.id, words)}
      countOf={countOf}
      noteOf={howItWasSearched}
    >
      {({ items }) => <FoundFiles key={words} files={items} node={node} />}
    </ComputerAnswer>
  );
}
