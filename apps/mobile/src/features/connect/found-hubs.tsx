import { Server } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Spinner, Text, XStack } from 'tamagui';

import type { FoundHub } from '@/desktop/desktop-shell';

import { canFindHubs, findHubs } from './find-hubs';
import { useHubCheck } from './use-hub-check';

function useSearch(): readonly FoundHub[] | undefined {
  const [found, setFound] = useState<readonly FoundHub[] | undefined>(
    canFindHubs() ? undefined : [],
  );
  useEffect(() => {
    if (!canFindHubs()) return undefined;
    let wanted = true;
    void findHubs().then((hubs) => {
      if (wanted) setFound(hubs);
    });
    return () => {
      wanted = false;
    };
  }, []);
  return found;
}

export function FoundHubs({ onConnected }: { readonly onConnected: (hubUrl: string) => void }) {
  const found = useSearch();
  const { checking, problem, check } = useHubCheck();

  const connect = async (address: string) => {
    const hubUrl = await check(address);
    if (hubUrl !== undefined) onConnected(hubUrl);
  };

  if (found === undefined) {
    return (
      <XStack role="status" gap="$3" items="center">
        <Spinner color="$color" />
        <Text color="$textMuted">Looking for your hub on the tailnet…</Text>
      </XStack>
    );
  }
  if (found.length === 0) return null;
  return (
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
  );
}
