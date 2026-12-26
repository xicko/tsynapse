import { removeHidden } from '@/features/agents/text/plain-text';

const longest = 20_000;
const longestMessage = 150_000;

function parsed(said: unknown): unknown {
  if (typeof said !== 'string') return said;
  if (said.length > longestMessage) return undefined;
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
