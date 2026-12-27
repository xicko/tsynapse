import { Download } from '@tamagui/lucide-icons';

import type { PageFile } from './locked-file';

const untilItIsRead = 60_000;

export const givingPage = {
  label: 'Download the page',
  failed: 'Could not download the page',
  icon: Download,
};

export function givePage({ name, html }: PageFile): Promise<void> {
  const address = URL.createObjectURL(new Blob([html], { type: 'text/html' }));
  const link = document.createElement('a');
  link.href = address;
  link.download = name;
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(address), untilItIsRead);
  return Promise.resolve();
}
