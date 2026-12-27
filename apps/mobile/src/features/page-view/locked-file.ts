import { t } from '@lingui/core/macro';
import { safeFileName } from '@/features/files/on-device/safe-file-name';

import { removeHidden } from '@/features/agents/text/plain-text';

export type PageFile = { readonly name: string; readonly html: string };

const reachesNothing = [
  "default-src 'none'",
  "script-src 'unsafe-inline'",
  "style-src 'unsafe-inline'",
  'img-src data: blob:',
  'font-src data:',
  'media-src data: blob:',
  "base-uri 'none'",
  "form-action 'none'",
].join('; ');

const lock = `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="${reachesNothing}">`;

export function lockedFile(title: string, html: string): PageFile {
  const name = removeHidden(title).trim() || t`Page`;
  return {
    name: safeFileName(`${name}.html`),
    html: lock + html.replace(/^\ufeff/, ''),
  };
}
