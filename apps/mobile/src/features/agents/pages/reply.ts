import { removeHidden } from '@/components/plain-text';

const mention = /(^|[^\p{L}\p{N}\\])@(?=\S)/gu;

export function messageFrom(title: string, offered: string): string {
  const name = removeHidden(title).replace(/\s+/g, ' ').trim();
  return `From the page “${name}”:\n\n${offered}`.replace(mention, '$1\\@');
}
