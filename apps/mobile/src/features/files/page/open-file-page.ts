import { router, type Href } from 'expo-router';

import { closeSheets } from '@/navigation/close-sheets';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

export const filePageHref = (fileId: string): Href => ({
  pathname: '/storage/pages/[fileId]',
  params: { fileId },
});

export async function openFilePage(fileId: string): Promise<void> {
  await closeSheets();
  if (hasDetails()) openOnTab({ pathname: '/storage', params: { show: fileId, page: fileId } });
  else router.navigate(filePageHref(fileId));
}

export function closeFilePage(): void {
  if (hasDetails()) router.setParams({ page: undefined });
  else if (router.canGoBack()) router.back();
  else router.replace('/storage');
}
