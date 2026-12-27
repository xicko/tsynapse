import { plural, t } from '@lingui/core/macro';
import { Button } from '../components/button';

type ShowMoreProps = {
  readonly more?: number | undefined;
  readonly step?: number;
  readonly inWords?: (next: number) => string;
  readonly of?: string;
  readonly open?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onPress: () => void;
};

export const showNext = (next: number) => plural(next, { other: 'Show # more' });

export function moreWords(left: number | undefined, step = left, inWords = showNext): string {
  if (left === undefined || step === undefined) return t`Show more`;
  const next = Math.min(step, left);
  const rest = next < left && plural(left, { other: '(# left)' });
  return [inWords(next), rest].filter(Boolean).join(' ');
}

export function ShowMore({
  more,
  step,
  inWords,
  of,
  open,
  busy = false,
  disabled = false,
  onPress,
}: ShowMoreProps) {
  const words = open ? t`Show less` : moreWords(more, step, inWords);
  return (
    <Button
      look="outline"
      self="flex-start"
      minH="$8"
      busy={busy}
      disabled={disabled}
      {...(open === undefined ? {} : { 'aria-expanded': open })}
      {...(of ? { 'aria-label': `${words}, ${of}` } : {})}
      onPress={onPress}
    >
      {words}
    </Button>
  );
}
