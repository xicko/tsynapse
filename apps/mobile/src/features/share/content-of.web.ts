export const contentOf = (address: string): Promise<Uint8Array<ArrayBuffer>> =>
  Promise.reject(new Error(`Nothing is shared with a page in a browser: ${address}`));
