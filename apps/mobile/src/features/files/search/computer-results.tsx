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
import { useState } from 'react';
import { Spinner, Text, XStack, YStack } from 'tamagui';

import { sentence } from '@/features/nodes/capabilities';
import type { Answer } from '@/hub/unwrap';
import { useProblem } from '@/queries/use-problem';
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
        <Button
          look="outline"
          self="flex-start"
          aria-label={`Show all ${files.length} on ${node.displayName}`}
          onPress={() => setAll(true)}
        >
          {`Show all ${files.length}`}
        </Button>
      ) : null}
    </YStack>
  );
}

type ComputerResultsProps = { readonly node: Computer; readonly words: string };

export function ComputerResults({ node, words }: ComputerResultsProps) {
  const { data, error, isFetching, refetch } = useFileSearch(node.id, words);
  const problem = useProblem(error);
  const said = problem ? sentence(problem) : data && howItWasSearched(data);
  return (
    <YStack gap="$2" role="group" aria-label={node.displayName}>
      <XStack items="center" gap="$2" px="$1" minH={28}>
        <PlatformIcon platform={node.os} size={18} />
        <Text role="heading" flex={1} minW={0} fontWeight="600" numberOfLines={1}>
          {node.displayName}
        </Text>
        {isFetching ? <Spinner size="small" color="$textMuted" /> : null}
        <Text role="status" fontSize="$2" color="$textMuted">
          {isFetching ? 'Searching…' : problem ? 'No answer' : data && countOf(data)}
        </Text>
      </XStack>
      <SmoothHeight>
        <FadeIn key={data ? 'answered' : problem ? 'failed' : 'asked'}>
          <YStack gap="$2">
            {data ? <FoundFiles key={words} files={data.items} node={node} /> : null}
            {said ? (
              <Text px="$1" fontSize="$2" color="$textMuted">
                {said}
              </Text>
            ) : null}
            {problem && !isFetching ? (
              <Button
                look="outline"
                self="flex-start"
                aria-label={`Ask ${node.displayName} again`}
                onPress={() => void refetch()}
              >
                Ask again
              </Button>
            ) : null}
          </YStack>
        </FadeIn>
      </SmoothHeight>
    </YStack>
  );
}
