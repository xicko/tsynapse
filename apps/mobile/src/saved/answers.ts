type Paged = { readonly pages: readonly unknown[]; readonly pageParams?: readonly unknown[] };

export const isPaged = (data: unknown): data is Paged =>
  typeof data === 'object' && data !== null && 'pages' in data && Array.isArray(data.pages);

export function hasObstacle(data: unknown): boolean {
  if (isPaged(data)) return data.pages.some(hasObstacle);
  return (
    typeof data === 'object' && data !== null && 'obstacle' in data && data.obstacle !== undefined
  );
}
