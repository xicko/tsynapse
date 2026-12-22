export type FileKind =
  'image' | 'video' | 'audio' | 'spreadsheet' | 'archive' | 'pdf' | 'document' | 'code' | 'other';

const extensions: Readonly<Record<Exclude<FileKind, 'other'>, string>> = {
  image: 'jpg jpeg png gif webp svg bmp ico tiff heic heif avif',
  video: 'mp4 mkv mov webm avi wmv flv m4v',
  audio: 'mp3 wav flac ogg m4a aac wma opus',
  spreadsheet: 'csv xlsx xls ods tsv',
  archive: 'zip tar gz tgz 7z rar bz2 xz zst iso',
  pdf: 'pdf',
  document: 'txt md doc docx rtf odt log ppt pptx odp',
  code: 'js jsx ts tsx json html css scss py java kt swift c h cpp cs go rs php rb sh yaml yml toml sql xml',
};

const kindOfExtension: ReadonlyMap<string, FileKind> = new Map(
  Object.entries(extensions).flatMap(([kind, list]) =>
    list.split(' ').map((extension) => [extension, kind as FileKind] as const),
  ),
);

const mediaTypes: readonly (readonly [RegExp, FileKind])[] = [
  [/^image\//, 'image'],
  [/^video\//, 'video'],
  [/^audio\//, 'audio'],
  [/spreadsheet|ms-excel|csv/, 'spreadsheet'],
  [/zip|x-tar|compressed|x-rar|x-xz/, 'archive'],
  [/^application\/pdf/, 'pdf'],
  [/wordprocessing|msword|opendocument\.text|rtf|presentation|powerpoint/, 'document'],
  [/json|javascript|typescript|[/+]xml|html|x-sh|yaml/, 'code'],
  [/^text\//, 'document'],
];

export function kindOf(name: string, mediaType = ''): FileKind {
  const extension = /\.([^.]+)$/.exec(name)?.[1]?.toLowerCase() ?? '';
  const known = kindOfExtension.get(extension);
  if (known) return known;
  const type = mediaType.toLowerCase();
  return mediaTypes.find(([pattern]) => pattern.test(type))?.[1] ?? 'other';
}
