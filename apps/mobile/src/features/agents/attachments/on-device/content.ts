import { File } from 'expo-file-system';
import { ImageManipulator, SaveFormat } from 'expo-image-manipulator';

import { placeForCopy } from './copies';
import type { Content, Drawn, PictureFormat } from './types';

const quality = 0.85;
const formats = { jpeg: SaveFormat.JPEG, png: SaveFormat.PNG } as const;

async function draw(uri: string, longestSide: number): Promise<Drawn> {
  const context = ImageManipulator.manipulate(uri, {
    maxWidth: longestSide,
    maxHeight: longestSide,
  });
  try {
    const image = await context.renderAsync();
    return {
      width: image.width,
      height: image.height,
      save: async (format: PictureFormat) => {
        const saved = await image.saveAsync({ format: formats[format], compress: quality });
        return contentAt(saved.uri, `image/${format}`);
      },
      release: () => image.release(),
    };
  } finally {
    context.release();
  }
}

const isOurCopy = (uri: string) => uri.startsWith('file:');

export function contentAt(uri: string, mediaType: string | undefined): Content {
  const file = new File(uri);
  return {
    mediaType,
    sizeBytes: file.size,
    draw: (longestSide) => draw(uri, longestSide),
    keep: async (key) => {
      if (isOurCopy(uri)) await file.move(placeForCopy(key), { overwrite: true });
      else await file.copy(placeForCopy(key), { overwrite: true });
    },
    discard: () => {
      const picked = new File(uri);
      if (isOurCopy(uri) && picked.exists) picked.delete();
    },
  };
}
