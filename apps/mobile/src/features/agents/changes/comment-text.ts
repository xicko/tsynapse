import { t } from '@lingui/core/macro';
import type { LineComment } from './comment-store';
import { lineName } from '../sessions/steps/numbered-lines';

import { turnOfView } from './ranges';

export const mostComments = 50;
export const noteLimit = 1_000;
const contentLimit = 300;

const heading = 'Comments on the changes:';

function quoted({ content }: LineComment): string {
  const text = content.trimEnd();
  return `> ${text.length > contentLimit ? `${text.slice(0, contentLimit)}…` : text}`;
}

type Place = Omit<LineComment, 'note'>;

export function placeOf(comment: Place): string {
  const turn = turnOfView(comment.view);
  const line = lineName(comment);
  return turn ? t`${line} in turn ${turn}` : line;
}

function placeForAgent({ side, line, view }: Place): string {
  const turn = turnOfView(view);
  const place = side === 'old' ? `line ${line}, removed` : `line ${line}`;
  return turn ? `${place} in turn ${turn}` : place;
}

function asText(comment: LineComment): string {
  return [`${comment.path}, ${placeForAgent(comment)}:`, quoted(comment), comment.note.trim()].join(
    '\n',
  );
}

export function withComments(text: string, comments: readonly LineComment[]): string {
  if (comments.length === 0) return text;
  const listed = [heading, ...comments.map(asText)].join('\n\n');
  return text.trim() === '' ? listed : `${text}\n\n${listed}`;
}
