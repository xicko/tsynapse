import type { LineComment } from './comment-store';
import { lineName } from '../sessions/steps/numbered-lines';

import { turnOfView } from './ranges';

export const mostComments = 50;
export const noteLimit = 1_000;
export const contentLimit = 300;

const heading = 'Comments on the changes:';

function quoted({ content }: LineComment): string {
  const text = content.trimEnd();
  return `> ${text.length > contentLimit ? `${text.slice(0, contentLimit)}…` : text}`;
}

export function placeOf(comment: Omit<LineComment, 'note'>): string {
  const turn = turnOfView(comment.view);
  return turn ? `${lineName(comment)} in turn ${turn}` : lineName(comment);
}

function asText(comment: LineComment): string {
  return [`${comment.path}, ${placeOf(comment)}:`, quoted(comment), comment.note.trim()].join('\n');
}

export function withComments(text: string, comments: readonly LineComment[]): string {
  if (comments.length === 0) return text;
  const listed = [heading, ...comments.map(asText)].join('\n\n');
  return text.trim() === '' ? listed : `${text}\n\n${listed}`;
}
