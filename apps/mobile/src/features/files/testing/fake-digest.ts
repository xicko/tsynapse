import { sha256 } from '@noble/hashes/sha2.js';
import { bytesToHex } from '@noble/hashes/utils.js';
import { File, FileMode } from 'expo-file-system';

import type { NativeDigest } from '../on-device/native-digest';

export function openDigest(uri: string): NativeDigest {
  const handle = new File(uri).open(FileMode.ReadOnly);
  const hash = sha256.create();
  let hashed = 0;
  return {
    next: (length) => {
      const bytes = handle.readBytes(length);
      hash.update(bytes);
      hashed += bytes.length;
      return Promise.resolve(hashed);
    },
    finish: () => bytesToHex(hash.digest()),
    close: () => handle.close(),
  };
}
