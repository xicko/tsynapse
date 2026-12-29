import { plural, t } from '@lingui/core/macro';
import { useMutation, useQuery } from '@tanstack/react-query';
import type { AgentSessionDocument } from '@tsynapse/api';
import { BottomSheet, Button, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { giveText } from '@/features/files/on-device/give-text';
import { safeFileName } from '@/features/files/on-device/safe-file-name';
import { useHub } from '@/hub/hub-session';
import { explainOlderHub } from '@/hub/older-hub';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { QueryView } from '@/queries/query-view';

import { saveToFiles, useSaveToFiles } from '../artifacts/save-to-files';
import { agentKeys } from '../keys';

import { givingSession } from './giving-session';

const sheetId = 'export-sheet';

type ExportRequest = { readonly sessionId: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'export-sheet': SheetDefinition<{ payload: ExportRequest }>;
  }
}

function useDocument(sessionId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.sessionDocument(sessionId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/markdown', {
          params: { path: { sessionId } },
          signal,
        }),
      ).catch(explainOlderHub),
    staleTime: Infinity,
    gcTime: 0,
  });
}

function whatIsLeftOut(count: number): string {
  if (count === 0) return t`Nothing in it looks like a key`;
  return plural(count, {
    one: '# place that looks like a key is left out',
    other: '# places that look like keys are left out',
  });
}

type GiveProps = ExportRequest & { readonly document: AgentSessionDocument };

function Give({ sessionId, document }: GiveProps) {
  const { save, isPending: isSaving } = useSaveToFiles();
  const hide = () => SheetManager.hide(sheetId);
  const giving = useMutation({
    mutationKey: agentKeys.giveSession(sessionId),
    mutationFn: () =>
      giveText({
        name: safeFileName(document.name),
        text: document.text,
        mediaType: 'text/markdown;charset=utf-8',
        appleType: 'net.daringfireball.markdown',
      }),
    onSuccess: hide,
    onError: (error) => showFailure(givingSession.failed, error),
  });
  const saveIt = async () => {
    await save([{ sessionId }]);
    await hide();
  };
  return (
    <>
      <Notice
        title={whatIsLeftOut(document.keysLeftOut)}
        message={t`Passwords, names and private texts can still be in it. Read it before you give it to others.`}
      />
      <YStack gap="$2">
        <Button
          look="primary"
          icon={givingSession.icon}
          busy={giving.isPending}
          onPress={() => giving.mutate()}
        >
          {givingSession.label}
        </Button>
        <Button icon={saveToFiles.icon} busy={isSaving} onPress={() => void saveIt()}>
          {saveToFiles.label}
        </Button>
      </YStack>
    </>
  );
}

function ExportBody({ sessionId }: ExportRequest) {
  const query = useDocument(sessionId);
  return (
    <QueryView
      query={query}
      fits="content"
      loading={t`Writing the document…`}
      failed={t`Could not write the document`}
    >
      {(document) => <Give sessionId={sessionId} document={document} />}
    </QueryView>
  );
}

export function ExportSheet({ payload }: SheetProps<'export-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Export as Markdown`}>
      <Text fontSize="$3" color="$textMuted">
        {t`What you and the agent wrote, with commands and results in short. Pictures and files are only named.`}
      </Text>
      {payload ? <ExportBody {...payload} /> : null}
    </BottomSheet>
  );
}
