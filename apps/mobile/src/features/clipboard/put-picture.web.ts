import { asPng } from './as-png.web';

export async function putPicture(reading: Promise<ArrayBuffer>, mediaType: string): Promise<void> {
  const picture = reading.then((bytes) => asPng(new Blob([bytes], { type: mediaType })));
  const writing = navigator.clipboard.write([new ClipboardItem({ 'image/png': picture })]);
  await Promise.all([picture, writing]);
}
