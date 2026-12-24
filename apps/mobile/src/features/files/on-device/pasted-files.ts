import type { NamedFile } from './dropped-files';

type Pasted = Pick<DataTransfer, 'types' | 'files'>;

const twoDigits = (value: number) => String(value).padStart(2, '0');

export function momentOf(now: Date): string {
  const day = [now.getFullYear(), now.getMonth() + 1, now.getDate()].map(twoDigits).join('-');
  const time = [now.getHours(), now.getMinutes(), now.getSeconds()].map(twoDigits).join('.');
  return `${day} ${time}`;
}

function pictureName({ type }: File, now: Date): string {
  const ending = type.replace(/^image\//, '').replace(/^jpeg$/, 'jpg');
  return `Screenshot ${momentOf(now)}.${ending}`;
}

function nameOf(file: File, now: Date): string {
  const unnamed = /^(image\.\w+)?$/.test(file.name) && file.type.startsWith('image/');
  return unnamed ? pictureName(file, now) : file.name;
}

export function readPaste(
  pasted: Pasted | null,
  intoText: boolean,
  now: Date,
): readonly NamedFile[] {
  if (!pasted || (intoText && pasted.types.includes('text/plain'))) return [];
  return Array.from(pasted.files).map((file) => ({ file, name: nameOf(file, now) }));
}
