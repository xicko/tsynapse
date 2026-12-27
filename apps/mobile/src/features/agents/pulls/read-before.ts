import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

export const stillNew = 30_000;
const longAgo = 2 * 60_000;

type Asked = {
  readonly dataUpdatedAt: number;
  readonly isFetching: boolean;
  readonly isPaused: boolean;
  readonly isError: boolean;
};

export type Age = { readonly old: string | undefined; readonly looking: boolean };

export function useAge({ dataUpdatedAt, isFetching, isPaused, isError }: Asked): Age {
  const now = useNow();
  const isUnsure = isFetching || isPaused || isError;
  const isOld = isUnsure && now - dataUpdatedAt > longAgo;
  return { old: isOld ? `as of ${clockTime(dataUpdatedAt, now)}` : undefined, looking: isFetching };
}
