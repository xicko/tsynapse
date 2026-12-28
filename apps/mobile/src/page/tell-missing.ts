import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { useHubStore } from '@/hub/hub-store';

import { loadPage } from './load-page';
import { lookForPage } from './look-for-page';

export async function tellMissing(): Promise<void> {
  const { hubUrl } = useHubStore.getState();
  if (hubUrl === null) return;
  const finding = await lookForPage(hubUrl, new AbortController().signal);
  if (finding === 'looking') return;
  if (finding === 'updated') {
    showToast({
      title: t`The hub was updated`,
      message: t`This page is older than the hub. Load the page again to continue.`,
      tone: 'warning',
      action: { label: t`Load again`, onPress: loadPage },
    });
    return;
  }
  showToast({
    title: t`Could not load this screen`,
    message: finding.problem,
    tone: 'error',
  });
}
