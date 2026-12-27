import { t } from '@lingui/core/macro';
import { keepBlob } from './copies.web';
import type { Content, Drawn, PictureFormat } from './types';

const quality = 0.85;

export async function loadPicture(content: Blob): Promise<HTMLImageElement> {
  const address = URL.createObjectURL(content);
  try {
    const picture = new Image();
    picture.src = address;
    await picture.decode();
    return picture;
  } finally {
    URL.revokeObjectURL(address);
  }
}

function encoded(canvas: HTMLCanvasElement, format: PictureFormat): Promise<Content> {
  return new Promise((resolve, reject) => {
    canvas.toBlob(
      (made) => {
        if (made) resolve(contentOf(made));
        else reject(new Error(t`The browser cannot save the picture.`));
      },
      `image/${format}`,
      quality,
    );
  });
}

async function draw(content: Blob, longestSide: number): Promise<Drawn> {
  const picture = await loadPicture(content);
  const { naturalWidth, naturalHeight } = picture;
  const scale = Math.min(longestSide / Math.max(naturalWidth, naturalHeight, 1), 1);
  const width = Math.max(Math.round(naturalWidth * scale), 1);
  const height = Math.max(Math.round(naturalHeight * scale), 1);
  const canvas = document.createElement('canvas');
  return {
    width,
    height,
    save: (format) => {
      canvas.width = width;
      canvas.height = height;
      const context = canvas.getContext('2d');
      if (!context) return Promise.reject(new Error(t`The browser cannot draw the picture.`));
      context.imageSmoothingQuality = 'high';
      if (format === 'jpeg') {
        context.fillStyle = 'white';
        context.fillRect(0, 0, width, height);
      }
      context.drawImage(picture, 0, 0, width, height);
      return encoded(canvas, format);
    },
    release: () => {
      canvas.width = 0;
      canvas.height = 0;
    },
  };
}

export function contentOf(content: Blob): Content {
  return {
    mediaType: content.type || undefined,
    sizeBytes: content.size,
    draw: (longestSide) => draw(content, longestSide),
    keep: (key) => {
      keepBlob(key, content);
      return Promise.resolve();
    },
    discard: () => undefined,
  };
}
