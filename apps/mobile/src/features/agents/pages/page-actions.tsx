import { ExternalLink } from '@tamagui/lucide-icons';
import { useMutation } from '@tanstack/react-query';
import type { AgentPage } from '@tsynapse/api';
import { Button, showToast } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { openAddress } from '@/features/notes/open-address';
import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useHubAddress } from '@/hub/use-hub-address';

import { agentKeys } from '../keys';

import { lockedFile } from './locked-file';
import { viewAddress } from './page-address';
import { givePage, givingPage } from './page-file';

const square = { look: 'ghost', width: 44, height: 44, p: 0 } as const;

export function PageActions({ page }: { readonly page: AgentPage }) {
  const { api } = useHub();
  const hubAddress = useHubAddress();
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
      <Button
        {...square}
        aria-label="Open in the browser"
        icon={<ExternalLink size={20} />}
        onPress={() => void openAddress(viewAddress(hubAddress, page.id))}
      />
    </XStack>
  );
}
