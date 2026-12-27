export function contentOf(address: string): Promise<Uint8Array<ArrayBuffer>> {
  throw new Error(`Nothing is shared with a page in a browser: ${address}`);
}
