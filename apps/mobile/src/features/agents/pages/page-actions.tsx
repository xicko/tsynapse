import { useMutation } from '@tanstack/react-query';
import type { AgentPage } from '@tsynapse/api';
import { Button, showToast } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { lockedFile } from '@/features/page-view/locked-file';
import { OpenInBrowser } from '@/features/page-view/open-in-browser';
import { givePage, givingPage } from '@/features/page-view/page-file';
import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const square = { look: 'ghost', width: 44, height: 44, p: 0 } as const;

export function PageActions({ page }: { readonly page: AgentPage }) {
  const { api } = useHub();
  const giving = useMutation({
    mutationKey: agentKeys.givePage(page.id),
    mutationFn: async () => {
      const html = await unwrap(
        api.GET('/agent-attachments/{attachmentId}/content', {
          params: { path: { attachmentId: page.id } },
          parseAs: 'text',
        }),
      );
      await givePage(lockedFile(page.title, html));
    },
    onError: (error) =>
      showToast({ title: givingPage.failed, message: failureMessage(error), tone: 'error' }),
  });
  return (
    <XStack>
      <Button
        {...square}
        aria-label={givingPage.label}
        icon={<givingPage.icon size={20} />}
        busy={giving.isPending}
        onPress={() => giving.mutate()}
      />
      <OpenInBrowser place={`/agent-pages/${page.id}`} />
    </XStack>
  );
}
