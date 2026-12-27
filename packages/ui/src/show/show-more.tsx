import { Button } from '../components/button';

type Unit = readonly [one: string, several: string];

type ShowMoreProps = {
  readonly more?: number | undefined;
  readonly unit?: Unit;
  readonly of?: string;
  readonly open?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onPress: () => void;
};

export function moreWords(more: number | undefined, unit?: Unit): string {
  if (more === undefined) return 'Show more';
  const words = ['Show', more.toLocaleString('en'), 'more'];
  return (unit ? [...words, unit[more === 1 ? 0 : 1]] : words).join(' ');
}

export function ShowMore({
  more,
  unit,
  of,
  open,
  busy = false,
  disabled = false,
  onPress,
}: ShowMoreProps) {
  const words = open ? 'Show less' : moreWords(more, unit);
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
