const pictureTypes = new Set(['image/png', 'image/jpeg', 'image/gif', 'image/webp']);

type Pasted = {
  readonly onText: (text: string) => void;
  readonly onPicture: (address: string) => void;
  readonly onUnreadable: () => void;
};

function addressOf(picture: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      if (typeof reader.result === 'string') resolve(reader.result);
    };
    reader.onerror = () => reject(new Error('The picture cannot be read.'));
    reader.readAsDataURL(picture);
  });
}

async function pictureInClipboard(): Promise<Blob | undefined> {
  for (const item of await navigator.clipboard.read()) {
    const type = item.types.find((known) => pictureTypes.has(known));
    if (type) return item.getType(type);
  }
  return undefined;
}

async function handOver(attached: Blob | undefined, onPicture: Pasted['onPicture']): Promise<void> {
  const picture = attached ?? (await pictureInClipboard());
  if (picture) onPicture(await addressOf(picture));
}

export function takePasted(
  content: DataTransfer | null,
  { onText, onPicture, onUnreadable }: Pasted,
): void {
  const text = content?.getData('text/plain') ?? '';
  if (text !== '') {
    onText(text);
    return;
  }
  const attached = Array.from(content?.files ?? []).find(({ type }) => pictureTypes.has(type));
  handOver(attached, onPicture).catch(onUnreadable);
}
