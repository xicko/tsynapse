import { setImageAsync } from 'expo-clipboard';

import { encodeBase64 } from '@/features/terminals/connection/bytes';

export async function putPicture(reading: Promise<ArrayBuffer>, _mediaType: string): Promise<void> {
  await setImageAsync(encodeBase64(new Uint8Array(await reading)));
}
