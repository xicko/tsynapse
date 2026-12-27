import { plural } from '@lingui/core/macro';
import type { AgentConversationMessage, AgentEvent } from '@tsynapse/api';

import { timelineRows, type StoredRow } from '../sessions/timeline-rows';

export type ConversationRow =
  StoredRow | { readonly kind: 'used'; readonly key: string; readonly tools: number };

const known = new WeakMap<AgentConversationMessage, readonly ConversationRow[]>();

function toEvent({ position, kind, text, cut, at = '' }: AgentConversationMessage): AgentEvent {
  return { sequence: position, kind, text: cut ? `${text}…` : text, at };
}

function rowsOf(message: AgentConversationMessage): readonly ConversationRow[] {
  const { position, steps = 0 } = message;
  const said = timelineRows([toEvent(message)]).filter((row) => row.kind !== 'live');
  if (steps === 0) return said;
  return [{ kind: 'used', key: `used ${position}`, tools: steps }, ...said];
}

export function conversationRows(
  messages: readonly AgentConversationMessage[],
): readonly ConversationRow[] {
  return messages.flatMap((message) => {
    const rows = known.get(message) ?? rowsOf(message);
    known.set(message, rows);
    return rows;
  });
}

export const usedText = (tools: number) =>
  plural(tools, { one: 'Used a tool', other: 'Used # tools' });
