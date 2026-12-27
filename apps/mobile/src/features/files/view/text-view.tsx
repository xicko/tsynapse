import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { FadeIn, SmoothHeight, Text } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';
import { Platform } from 'react-native';
import { YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { WaitingState } from '@/queries/waiting-state';

import { formatBytes } from '../file-facts';
import { fileKeys } from '../keys';
import { NotShown } from './not-shown';

const mostRead = 64_000;
const firstLines = 16;
const firstLetters = 3_000;
const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, Menlo, Consolas, "DejaVu Sans Mono", monospace',
});

const beginningOf = (text: string) =>
  text.split('\n', firstLines).join('\n').slice(0, firstLetters);

function Beginning({ file }: { readonly file: HubFile }) {
  const { api } = useHub();
  const [whole, setWhole] = useState(false);
  const { data, error, refetch } = useQuery({
    queryKey: fileKeys.text(file.id),
    staleTime: Infinity,
    queryFn: async ({ signal }) => {
      const { data: bytes } = await api.GET('/files/{fileId}/view', {
        params: { path: { fileId: file.id }, header: { Range: `bytes=0-${mostRead - 1}` } },
        parseAs: 'arrayBuffer',
        signal,
      });
      return new TextDecoder().decode(bytes ?? new ArrayBuffer(0));
    },
  });
  if (error) return <NotShown what="text" onRetry={() => void refetch()} />;
  if (data === undefined) return <WaitingState message={t`Loading the text…`} />;
  const beginning = beginningOf(data);
  const cut = file.sizeBytes > mostRead;
  return (
    <FadeIn>
      <YStack gap="$2" items="flex-start">
        <YStack self="stretch" bg="$field" rounded="$5" p="$3">
          <Text select="text" fontSize="$2" wordWrap="break-word" style={{ fontFamily: monospace }}>
            {whole ? data : beginning}
          </Text>
        </YStack>
        {whole || beginning === data ? null : <ShowMore onPress={() => setWhole(true)} />}
        {whole && cut ? (
          <Text fontSize="$2" color="$textMuted">
            {t`These are the first ${{ bytes: formatBytes(mostRead) }}. Download the file to see the rest.`}
          </Text>
        ) : null}
      </YStack>
    </FadeIn>
  );
}

export function TextView({ file }: { readonly file: HubFile }) {
  return (
    <SmoothHeight>
      <Beginning file={file} />
    </SmoothHeight>
  );
}
