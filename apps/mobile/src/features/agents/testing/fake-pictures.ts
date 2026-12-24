import type { ImagePickerAsset } from 'expo-image-picker';
import { Directory, File, Paths } from 'expo-file-system';

import { pictureBytes, pictureIn, type DrawnPicture } from './drawn-picture';

type Limits = { readonly maxWidth: number; readonly maxHeight: number };
type Saving = { readonly format: 'jpeg' | 'png' };

const picked: ImagePickerAsset[] = [];
let count = 0;
export const camera = { granted: true };
export const libraryAsked: object[] = [];

function store(folder: string, name: string, content: Uint8Array): string {
  const directory = new Directory(Paths.cache, folder);
  directory.create({ intermediates: true, idempotent: true });
  const file = new File(directory, name);
  file.writeSync(content);
  return file.uri;
}

export function nextPhoto(name: string, picture: DrawnPicture | Uint8Array): void {
  count += 1;
  const isDrawn = !(picture instanceof Uint8Array);
  const uri = store(`ImagePicker-${count}`, name, isDrawn ? pictureBytes(picture) : picture);
  const size = isDrawn ? { width: picture.width, height: picture.height } : { width: 0, height: 0 };
  picked.push({ uri, fileName: name, ...size, ...(isDrawn ? { mimeType: picture.type } : {}) });
}

export const waitingPhotos = () => picked.length;

function pick() {
  const assets = picked.splice(0);
  return Promise.resolve(
    assets.length > 0 ? { canceled: false, assets } : { canceled: true, assets: null },
  );
}

export function launchImageLibraryAsync(options: object) {
  libraryAsked.push(options);
  return pick();
}

export const launchCameraAsync = pick;
export const requestCameraPermissionsAsync = () => Promise.resolve({ granted: camera.granted });

export const SaveFormat = { JPEG: 'jpeg', PNG: 'png' };

export const ImageManipulator = {
  manipulate: (uri: string, { maxWidth, maxHeight }: Limits) => ({
    renderAsync: async () => {
      const picture = pictureIn(await new File(uri).bytes());
      if (!picture) throw new Error('It cannot be decoded.');
      const scale = Math.min(maxWidth / picture.width, maxHeight / picture.height, 1);
      const width = Math.round(picture.width * scale);
      const height = Math.round(picture.height * scale);
      return {
        width,
        height,
        saveAsync: ({ format }: Saving) => {
          count += 1;
          const made = pictureBytes({ type: `image/${format}`, width, height });
          const saved = store('ImageManipulator', `made-${count}`, made);
          return Promise.resolve({ uri: saved, width, height });
        },
        release: () => undefined,
      };
    },
    release: () => undefined,
  }),
};
