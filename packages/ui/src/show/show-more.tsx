import { plural, t } from '@lingui/core/macro';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';

import { Button } from '../components/button';
import { QuietButton } from '../components/quiet-button';

type ShowMoreProps = {
  readonly more?: number | undefined;
  readonly step?: number;
  readonly inWords?: (next: number) => string;
  readonly of?: string;
  readonly open?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly quiet?: boolean;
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
  quiet = false,
  onPress,
}: ShowMoreProps) {
  const words = open ? t`Show less` : moreWords(more, step, inWords);
  const shared = {
    self: 'flex-start',
    busy,
    disabled,
    ...(open === undefined ? {} : { 'aria-expanded': open }),
    ...(of ? { 'aria-label': `${words}, ${of}` } : {}),
    onPress,
  } as const;
  if (quiet) {
    return (
      <QuietButton {...shared} mx="$-2" icon={open ? ChevronUp : ChevronDown}>
        {words}
      </QuietButton>
    );
  }
  return (
    <Button {...shared} look="outline" minH="$8">
      {words}
    </Button>
  );
}
