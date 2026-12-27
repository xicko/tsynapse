import type { FoundFile, Node } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import {
  Button,
  FadeIn,
  Group,
  PlatformIcon,
  Row,
  SmoothHeight,
  type MenuItem,
} from '@tsynapse/ui';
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

const shownAtFirst = 5;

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
  const [all, setAll] = useState(false);
  const menuOf = useFoundFileMenu(node);
  const shown = all ? files : files.slice(0, shownAtFirst);
  if (files.length === 0) return null;
  return (
    <YStack gap="$2">
      <Group>
        {shown.map((file) => (
          <FoundFileRow key={file.path} file={file} node={node} actions={menuOf(file)} />
        ))}
      </Group>
      {shown.length < files.length ? (
        <ShowMore
          more={files.length - shown.length}
          of={node.displayName}
          onPress={() => setAll(true)}
        />
      ) : null}
    </YStack>
  );
}

type ComputerResultsProps = { readonly node: Computer; readonly words: string };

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
