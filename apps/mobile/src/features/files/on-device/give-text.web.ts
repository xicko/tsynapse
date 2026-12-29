import type { TextFile } from './give-text';

const untilItIsRead = 60_000;

export function giveText({ name, text, mediaType }: TextFile): Promise<void> {
  const address = URL.createObjectURL(new Blob([text], { type: mediaType }));
  const link = document.createElement('a');
  link.href = address;
  link.download = name;
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(address), untilItIsRead);
  return Promise.resolve();
}
