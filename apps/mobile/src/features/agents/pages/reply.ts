import { removeHidden } from '../text/plain-text';

const longest = 20_000;
const mention = /(^|[^\p{L}\p{N}\\])@(?=\S)/gu;

function parsed(said: unknown): unknown {
  if (typeof said !== 'string') return said;
  try {
    return JSON.parse(said);
  } catch {
    return undefined;
  }
}

export function offeredBy(said: unknown): string | undefined {
  const offer = parsed(said);
  if (typeof offer !== 'object' || offer === null) return undefined;
  if (!('page' in offer) || offer.page !== 'reply') return undefined;
  if (!('text' in offer) || typeof offer.text !== 'string') return undefined;
  return removeHidden(offer.text.slice(0, longest)).trim() || undefined;
}

export function messageFrom(title: string, offered: string): string {
  const name = removeHidden(title).replace(/\s+/g, ' ').trim();
  return `From the page “${name}”:\n\n${offered}`.replace(mention, '$1\\@');
}
