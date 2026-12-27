import { loadPicture } from '@/features/agents/attachments/on-device/content.web';

const png = 'image/png';

export async function asPng(content: Blob): Promise<Blob> {
  if (content.type === png) return content;
  const picture = await loadPicture(content);
  const canvas = document.createElement('canvas');
  canvas.width = picture.naturalWidth;
  canvas.height = picture.naturalHeight;
  canvas.getContext('2d')?.drawImage(picture, 0, 0);
  const drawn = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, png));
  if (!drawn) throw new Error('This browser cannot draw the picture.');
  return drawn;
}
