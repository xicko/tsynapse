import { t } from '@lingui/core/macro';
import type { MockLocation } from '@tsynapse/api';
import { Problem, Reveal } from '@tsynapse/ui';

import { useIsSlow } from '@/components/sending-line';
import { clockTime } from '@/time/format-time';

import { StillRunning } from './still-running';
import { isConfirmed } from './unconfirmed';

type PhoneNewsProps = {
  readonly location: MockLocation | undefined;
  readonly running: MockLocation | undefined;
  readonly now: number;
  readonly clockAhead: number;
};

function unsureOf(location: MockLocation | undefined, { now, clockAhead }: PhoneNewsProps) {
  if (!location || isConfirmed(location)) return undefined;
  if (location.state === 'running') return t`The phone has not confirmed yet.`;
  const last = Date.parse(location.mayLastUntil);
  if (location.state === 'asked' || last <= now) return undefined;
  const until = clockTime(last - clockAhead, now);
  return t`The phone has not confirmed yet. Its location may stay changed until ${until}.`;
}

export function PhoneNews(props: PhoneNewsProps) {
  const { location, running, clockAhead } = props;
  const unsure = unsureOf(location, props);
  const isSlow = useIsSlow(unsure !== undefined);
  return (
    <>
      <Reveal open={running !== undefined} inGap="$3">
        {running ? <StillRunning location={running} clockAhead={clockAhead} /> : null}
      </Reveal>
      <Reveal open={isSlow && unsure !== undefined} inGap="$3">
        <Problem tone="warning">{unsure}</Problem>
      </Reveal>
    </>
  );
}
