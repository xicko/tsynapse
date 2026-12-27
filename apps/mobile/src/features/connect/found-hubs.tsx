import { plural, t } from '@lingui/core/macro';
import { Group, Problem, Reveal, Row, Section } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { useEffect, useState } from 'react';

import type { FoundHub } from '@/desktop/desktop-shell';
import type { CheckedHub } from '@/hub/change-hub';

import { canFindHubs, findHubs } from './find-hubs';
import { useHubCheck } from './use-hub-check';

const lookAgainAfter = 5_000;

function useSearch(): readonly FoundHub[] | undefined {
  const [found, setFound] = useState<readonly FoundHub[] | undefined>(
    canFindHubs() ? undefined : [],
  );
  useEffect(() => {
    if (!canFindHubs()) return undefined;
    let wanted = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const look = async () => {
      const hubs = await findHubs();
      if (!wanted) return;
      setFound(hubs);
      if (hubs.length === 0) timer = setTimeout(() => void look(), lookAgainAfter);
    };
    void look();
    return () => {
      wanted = false;
      clearTimeout(timer);
    };
  }, []);
  return found;
}

function Looking() {
  return <Waiting label={t`Looking for your hub on the tailnet…`} />;
}

type FoundHubsProps = { readonly onConnected: (hub: CheckedHub) => Promise<unknown> };

export function FoundHubs({ onConnected }: FoundHubsProps) {
  const found = useSearch();
  const { checking, problem, check } = useHubCheck();
  const [chosen, setChosen] = useState<string>();

  const connect = async (address: string) => {
    setChosen(address);
    const checked = await check(address);
    if (checked) await onConnected(checked);
  };

  return (
    <Reveal open={found?.length !== 0} follows inGap="$5">
      {found === undefined ? (
        <Looking />
      ) : (
        <Section
          label={plural(found.length, { one: 'Found your hub', other: 'Found on your tailnet' })}
        >
          <Group>
            {found.map(({ name, address }) => (
              <Row
                key={address}
                title={t`Connect to ${name}`}
                detail={address}
                icon="hub"
                busy={checking && address === chosen}
                disabled={checking && address !== chosen}
                onPress={() => void connect(address)}
              />
            ))}
          </Group>
          <Reveal open={problem !== undefined} inGap="$2">
            <Problem pt="$2">{problem}</Problem>
          </Reveal>
        </Section>
      )}
    </Reveal>
  );
}
