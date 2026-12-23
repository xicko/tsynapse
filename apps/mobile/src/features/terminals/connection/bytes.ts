const largestCall = 8192;

export type Bytes = Uint8Array<ArrayBuffer>;

export function encodeBase64(bytes: Uint8Array): string {
  let text = '';
  for (let start = 0; start < bytes.length; start += largestCall) {
    text += String.fromCharCode(...bytes.subarray(start, start + largestCall));
  }
  return btoa(text);
}

export function decodeBase64(text: string): Bytes {
  return fromCharacters(atob(text));
}

export function fromCharacters(characters: string): Bytes {
  const bytes = new Uint8Array(characters.length);
  for (let index = 0; index < characters.length; index += 1) {
    bytes[index] = characters.charCodeAt(index);
  }
  return bytes;
}
