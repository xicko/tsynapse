export async function contentOf(address: string): Promise<Uint8Array<ArrayBuffer>> {
  const answer = await fetch(address);
  return new Uint8Array(await answer.arrayBuffer());
}
