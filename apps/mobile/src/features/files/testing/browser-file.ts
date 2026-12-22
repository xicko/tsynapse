type FakeFileOptions = { readonly onRead?: (start: number, end: number) => void };

export function browserFile(
  name: string,
  body: Uint8Array,
  { onRead }: FakeFileOptions = {},
): File {
  const slice = (start: number, end: number) => ({
    arrayBuffer: () => {
      onRead?.(start, end);
      return Promise.resolve(body.slice(start, end).buffer);
    },
  });
  const whole = () => Promise.reject(new Error('The whole file was read.'));
  return {
    name,
    type: 'video/mp4',
    size: body.length,
    slice,
    arrayBuffer: whole,
  } as unknown as File;
}
