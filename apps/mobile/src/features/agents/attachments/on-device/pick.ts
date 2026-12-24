import { getDocumentAsync } from 'expo-document-picker';
import {
  launchCameraAsync,
  launchImageLibraryAsync,
  requestCameraPermissionsAsync,
  type ImagePickerAsset,
} from 'expo-image-picker';
import { Platform } from 'react-native';

import { momentOf } from '@/features/files/on-device/pasted-files';

import { CameraRefusedError } from './camera-refused-error';
import { contentAt } from './content';
import type { Picked } from './types';

export const offersCamera = () => true;

const pickedPhoto = ({ uri, mimeType }: ImagePickerAsset, name: string): Picked => ({
  name,
  content: contentAt(uri, mimeType),
});

const madeNow = () => `Photo ${momentOf(new Date())}.jpg`;

export async function pickPhotos(atMost: number): Promise<readonly Picked[]> {
  const { assets } = await launchImageLibraryAsync({
    mediaTypes: ['images'],
    allowsMultipleSelection: true,
    orderedSelection: true,
    selectionLimit: atMost,
  });
  return (assets ?? []).map((asset) => pickedPhoto(asset, asset.fileName ?? madeNow()));
}

export async function takePhoto(): Promise<readonly Picked[]> {
  const { granted } = await requestCameraPermissionsAsync();
  if (!granted) throw new CameraRefusedError();
  const { assets } = await launchCameraAsync({ mediaTypes: ['images'] });
  return (assets ?? []).map((asset) => pickedPhoto(asset, madeNow()));
}

export async function pickFiles(): Promise<readonly Picked[]> {
  const { assets } = await getDocumentAsync({
    multiple: true,
    copyToCacheDirectory: Platform.OS !== 'android',
  });
  return (assets ?? []).map(({ uri, name, mimeType }) => ({
    name,
    content: contentAt(uri, mimeType),
  }));
}
