export type DrawnPicture = {
  readonly type: string;
  readonly width: number;
  readonly height: number;
  readonly padding?: string;
};

const start = 'picture:';

export function pictureBytes(picture: DrawnPicture): Uint8Array<ArrayBuffer> {
  return new TextEncoder().encode(start + JSON.stringify(picture));
}

export function pictureIn(bytes: Uint8Array): DrawnPicture | undefined {
  const text = new TextDecoder().decode(bytes);
  if (!text.startsWith(start)) return undefined;
  return JSON.parse(text.slice(start.length)) as DrawnPicture;
}
