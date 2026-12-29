import { t } from '@lingui/core/macro';
import { removeHidden } from '@/components/plain-text';
import type { TextFile } from '@/features/files/on-device/give-text';
import { safeFileName } from '@/features/files/on-device/safe-file-name';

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

export function lockedFile(title: string, html: string): TextFile {
  const name = removeHidden(title).trim() || t`Page`;
  return {
    name: safeFileName(`${name}.html`),
    text: lock + html.replace(/^\ufeff/, ''),
    mediaType: 'text/html',
    appleType: 'public.html',
  };
}
