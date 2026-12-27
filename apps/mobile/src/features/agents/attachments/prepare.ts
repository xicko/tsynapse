import { t } from '@lingui/core/macro';
import { isShown, largestFile, largestPicture, longestSide } from './attachment';
import type { Content, Drawn, Picked } from './on-device/types';

const fromPhones = /\.(heic|heif|avif)$/i;
const mayKnowThePlace = /^image\/(jpeg|webp)/;
const alsoReadable = /^image\/(heic|heif|avif)/;

export class NotAttachedError extends Error {
  constructor(message: string, cause?: unknown) {
    super(message, { cause });
    this.name = 'NotAttachedError';
  }
}

const isPicture = ({ name, content: { mediaType = '' } }: Picked) =>
  isShown(mediaType) || alsoReadable.test(mediaType) || fromPhones.test(name);

const canGoAsItIs = ({ mediaType = '' }: Content) =>
  isShown(mediaType) && !mayKnowThePlace.test(mediaType);

const fits = (content: Content, { width, height }: Drawn) =>
  canGoAsItIs(content) &&
  content.sizeBytes <= largestPicture &&
  Math.max(width, height) < longestSide;

const renamed = (name: string, { mediaType }: Content) =>
  `${name.replace(/\.[^.]*$/, '')}.${mediaType === 'image/png' ? 'png' : 'jpg'}`;

const isPhoto = (mediaType: string | undefined) =>
  !isShown(mediaType) || mediaType === 'image/jpeg';

async function smaller({ mediaType }: Content, drawn: Drawn): Promise<Content> {
  if (isPhoto(mediaType)) return drawn.save('jpeg');
  const sharp = await drawn.save('png');
  if (sharp.sizeBytes <= largestPicture) return sharp;
  sharp.discard();
  return drawn.save('jpeg');
}

export async function prepare(picked: Picked): Promise<Picked> {
  const { name, content } = picked;
  if (!isPicture(picked)) {
    if (content.sizeBytes > largestFile)
      throw new NotAttachedError(t`A file can have up to 50 MB.`);
    return picked;
  }
  let drawn: Drawn;
  try {
    drawn = await content.draw(longestSide);
  } catch (cause) {
    if (canGoAsItIs(content) && content.sizeBytes <= largestFile) return picked;
    throw new NotAttachedError(
      t`This picture cannot be read here. Save it as JPEG or PNG and add that.`,
      cause,
    );
  }
  try {
    if (fits(content, drawn)) return picked;
    const made = await smaller(content, drawn);
    content.discard();
    return { name: renamed(name, made), content: made };
  } catch (cause) {
    throw new NotAttachedError(t`Could not make this picture smaller.`, cause);
  } finally {
    drawn.release();
  }
}
