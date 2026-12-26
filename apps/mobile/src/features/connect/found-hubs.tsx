import { Server } from '@tamagui/lucide-icons';
import { Group, Reveal, Row, Section } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Spinner, Text, XStack } from 'tamagui';

import type { FoundHub } from '@/desktop/desktop-shell';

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
  return (
    <XStack role="status" gap="$3" items="center">
      <Spinner color="$color" />
      <Text color="$textMuted">Looking for your hub on the tailnet…</Text>
    </XStack>
  );
}

export function FoundHubs({ onConnected }: { readonly onConnected: (hubUrl: string) => void }) {
  const found = useSearch();
  const { checking, problem, check } = useHubCheck();

  const connect = async (address: string) => {
    const hubUrl = await check(address);
    if (hubUrl !== undefined) onConnected(hubUrl);
  };

  return (
    <Reveal open={found?.length !== 0} follows inGap="$5">
      {found === undefined ? (
        <Looking />
      ) : (
        <Section label={found.length === 1 ? 'Found your hub' : 'Found on your tailnet'}>
          <Group>
            {found.map(({ name, address }) => (
              <Row
                key={address}
                title={`Connect to ${name}`}
                detail={address}
                icon={Server}
                disabled={checking}
                onPress={() => void connect(address)}
              />
            ))}
          </Group>
          {problem ? (
            <Text role="alert" pt="$2" fontSize="$2" color="$dangerText">
              {problem}
            </Text>
          ) : null}
        </Section>
      )}
    </Reveal>
  );
}
