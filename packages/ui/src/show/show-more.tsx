import { Button } from '../components/button';

type Unit = readonly [one: string, several: string];

type ShowMoreProps = {
  readonly more?: number | undefined;
  readonly step?: number;
  readonly unit?: Unit;
  readonly of?: string;
  readonly open?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onPress: () => void;
};

export function moreWords(left: number | undefined, unit?: Unit, step = left): string {
  if (left === undefined || step === undefined) return 'Show more';
  const next = Math.min(step, left);
  const words = ['Show', next.toLocaleString('en'), 'more'];
  if (unit) words.push(unit[next === 1 ? 0 : 1]);
  if (next < left) words.push(`(${left.toLocaleString('en')} left)`);
  return words.join(' ');
}

export function ShowMore({
  more,
  step,
  unit,
  of,
  open,
  busy = false,
  disabled = false,
  onPress,
}: ShowMoreProps) {
  const words = open ? 'Show less' : moreWords(more, unit, step);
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
