export function ownRelease(): string | undefined {
  const named = document.querySelector<HTMLMetaElement>('meta[name="release"]');
  return named?.content || undefined;
}
