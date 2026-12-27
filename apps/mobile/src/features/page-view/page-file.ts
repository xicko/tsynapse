import { t } from '@lingui/core/macro';
import { Share2 } from '@tamagui/lucide-icons';
import { Directory, File, Paths } from 'expo-file-system';
import { shareAsync } from 'expo-sharing';

import type { PageFile } from './locked-file';

export const givingPage = {
  label: t`Share the page`,
  failed: t`Could not share the page`,
  icon: Share2,
};

export async function givePage({ name, html }: PageFile): Promise<void> {
  const folder = new Directory(Paths.cache, 'shared-page');
  if (folder.exists) folder.delete();
  folder.create({ intermediates: true });
  const file = new File(folder, name);
  await file.write(html);
  await shareAsync(file.uri, { mimeType: 'text/html', UTI: 'public.html', dialogTitle: name });
}
