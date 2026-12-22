import type { DownloadStore } from './types';

export const downloadStore: DownloadStore | undefined = undefined;

export const downloadInBrowser: ((url: string) => void) | undefined = (url) => {
  const link = document.createElement('a');
  link.href = url;
  link.download = '';
  document.body.append(link);
  link.click();
  link.remove();
};
