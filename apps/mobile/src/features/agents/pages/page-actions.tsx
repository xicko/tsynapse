import { t } from '@lingui/core/macro';
import { useMutation } from '@tanstack/react-query';
import type { AgentPage } from '@tsynapse/api';
import { Ellipsis, ExternalLink } from '@tamagui/lucide-icons';
import { IconButton, showMenu, showToast } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { giveText } from '@/features/files/on-device/give-text';
import { openAddress } from '@/features/notes/open-address';
import { lockedFile } from '@/features/page-view/locked-file';
import { givingPage } from '@/features/page-view/page-file';
import { viewAddress } from '@/features/page-view/page-place';
import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useHubAddress } from '@/hub/use-hub-address';
import { usePanelPlace } from '@/navigation/side-panel/side-panel';

import { saveToFiles, useSaveToFiles } from '../artifacts/save-to-files';
import { agentKeys } from '../keys';

export function PageActions({ page }: { readonly page: AgentPage }) {
  const { api } = useHub();
  const hubAddress = useHubAddress();
  const hasRoom = usePanelPlace() !== undefined;
  const { save, isPending: isSaving } = useSaveToFiles();
  const giving = useMutation({
    mutationKey: agentKeys.givePage(page.id),
    mutationFn: async () => {
      const html = await unwrap(
        api.GET('/agent-attachments/{attachmentId}/content', {
          params: { path: { attachmentId: page.id } },
          parseAs: 'text',
        }),
      );
      await giveText(lockedFile(page.title, html));
    },
    onError: (error) =>
      showToast({ title: givingPage.failed, message: failureMessage(error), tone: 'error' }),
  });
  const saving = {
    name: 'save',
    ...saveToFiles,
    run: () => void save([{ contentId: page.id }]),
    busy: isSaving,
  };
  const ofPage = [
    {
      name: 'give',
      label: givingPage.label,
      icon: givingPage.icon,
      run: () => giving.mutate(),
      busy: giving.isPending,
    },
    {
      name: 'browser',
      label: t`Open in the browser`,
      icon: ExternalLink,
      run: () => void openAddress(viewAddress(hubAddress, `/agent-pages/${page.id}`)),
      busy: false,
    },
  ];
  const actions = page.markdown ? [saving] : [saving, ...ofPage];
  if (hasRoom || page.markdown) {
    return (
      <XStack>
        {actions.map(({ name, label, icon, run, busy }) => (
          <IconButton key={name} label={label} icon={icon} busy={busy} onPress={run} />
        ))}
      </XStack>
    );
  }
  const title = revealHidden(page.title);
  return (
    <IconButton
      label={t`More for ${title}`}
      icon={Ellipsis}
      busy={actions.some(({ busy }) => busy)}
      onPress={(pressed) => showMenu(title, actions, pressed)}
    />
  );
}
