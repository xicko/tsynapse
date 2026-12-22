const longestName = 200;
const longestExtension = 20;
const forbidden = new Set('/\\:*?"<>|%#');
const encoder = new TextEncoder();

function sizeOf(text: string): number {
  return encoder.encode(text).length;
}

function cutTo(text: string, limit: number): string {
  let kept = '';
  for (const character of text) {
    if (sizeOf(kept + character) > limit) break;
    kept += character;
  }
  return kept;
}

export function safeFileName(name: string): string {
  const plain = Array.from(name, (character) =>
    character < ' ' || character === '\u007f' || forbidden.has(character) ? '_' : character,
  ).join('');
  const trimmed = plain.replace(/^[.\s]+|[.\s]+$/g, '');
  if (trimmed === '') return 'file';
  const dot = trimmed.lastIndexOf('.');
  const extension = dot > 0 ? trimmed.slice(dot) : '';
  if (sizeOf(extension) > longestExtension) return cutTo(trimmed, longestName);
  const stem = trimmed.slice(0, trimmed.length - extension.length);
  return cutTo(stem, longestName - sizeOf(extension)) + extension;
}
