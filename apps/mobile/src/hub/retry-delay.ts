const firstDelay = 1_000;

export function retryDelay(failures: number, longestDelay = 30_000): number {
  const delay = Math.min(longestDelay, firstDelay * 2 ** (failures - 1));
  return delay * (0.5 + Math.random() / 2);
}
