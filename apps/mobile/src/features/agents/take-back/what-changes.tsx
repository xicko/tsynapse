import { plural, t } from '@lingui/core/macro';
import type { AgentTakeBack } from '@tsynapse/api';

import { oneLineOrTwo, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { nameAndFolder } from '../changes/counts';
import { LineCounts } from '../sessions/steps/diff-view';

import {
  commitsStay,
  countsAsTheAgents,
  filesChange,
  othersStay,
  reasons,
  whatHappens,
} from './take-back-text';

const mostShown = 8;

type FileLineProps = {
  readonly path: string;
  readonly about: string;
  readonly added?: number;
  readonly removed?: number;
};

function FileLine({ path, about, added = 0, removed = 0 }: FileLineProps) {
  const { name, folder } = nameAndFolder(path);
  return (
    <XStack items="center" gap="$2">
      <YStack flex={1} minW={0}>
        <Text fontSize="$3" numberOfLines={1}>
          {revealHidden(name)}
        </Text>
        <Text fontSize="$1" color="$textMuted" numberOfLines={oneLineOrTwo()}>
          {revealHidden([about, folder].filter(Boolean).join(' · '))}
        </Text>
      </YStack>
      <LineCounts added={added} removed={removed} />
    </XStack>
  );
}

function More({ count }: { readonly count: number }) {
  if (count === 0) return null;
  return (
    <Text fontSize="$2" color="$textMuted">
      {plural(count, { one: '# file more', other: '# files more' })}
    </Text>
  );
}

export function ChangedFiles({ look }: { readonly look: AgentTakeBack }) {
  const { files, unlisted, added, removed } = look;
  const shown = files.slice(0, mostShown);
  if (shown.length === 0) return null;
  return (
    <YStack gap="$2">
      <XStack items="center" gap="$2">
        <Text flex={1} fontWeight="600">
          {filesChange(look)}
        </Text>
        <LineCounts added={added} removed={removed} />
      </XStack>
      {shown.map((file) => (
        <FileLine key={file.path} {...file} about={whatHappens[file.kind]} />
      ))}
      <More count={files.length - shown.length + unlisted} />
    </YStack>
  );
}

function StayingFiles({ look: { stays, staysUnlisted } }: { readonly look: AgentTakeBack }) {
  const shown = stays.slice(0, mostShown);
  if (shown.length === 0) return null;
  return (
    <YStack gap="$2">
      <Text fontWeight="600">{t`Stays as it is`}</Text>
      {shown.map(({ path, reason }) => (
        <FileLine key={path} path={path} about={reasons[reason]} />
      ))}
      <More count={stays.length - shown.length + staysUnlisted} />
    </YStack>
  );
}

export function WhatStays({ look }: { readonly look: AgentTakeBack }) {
  const left = [countsAsTheAgents(look), othersStay(look), commitsStay(look)].filter(
    (line) => line !== undefined,
  );
  return (
    <>
      <StayingFiles look={look} />
      {left.map((line) => (
        <Text key={line} fontSize="$2" color="$textMuted">
          {line}
        </Text>
      ))}
    </>
  );
}
