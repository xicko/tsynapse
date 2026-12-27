export function releaseOfPage(page: Document): string | undefined {
  const named = page.querySelector<HTMLMetaElement>('meta[name="release"]');
  return named?.content || undefined;
}
