import type { Device } from '@tsynapse/api';
import { Button, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { fullTime } from '@/time/format-time';

import { mainAddress } from './device-facts';
import { FactRow, FactSection } from './fact-section';

type TailnetProps = { readonly device: Device; readonly now: number };

function TailnetFacts({ device, now }: TailnetProps) {
  const { name, hostname, id, ownerLogin, tags, addresses } = device;
  const { exitNode, offeredNetworks = [], joinedAt, keyExpiresAt } = device;
  const shownAbove = mainAddress(device);
  return (
    <FactSection title="Tailscale">
      {addresses
        .filter((address) => address !== shownAbove)
        .map((address) => (
          <FactRow
            key={address}
            canCopy
            label={address.includes(':') ? 'IPv6 address' : 'IPv4 address'}
            value={address}
          />
        ))}
      <FactRow canCopy label="Full name" value={name} />
      <FactRow canCopy label="Hostname" value={hostname} />
      <FactRow canCopy label="ID" value={id} />
      {ownerLogin ? <FactRow canCopy label="Owner" value={ownerLogin} /> : null}
      {tags.length > 0 ? <FactRow canCopy label="Tags" value={tags.join(', ')} /> : null}
      {exitNode === undefined ? null : (
        <FactRow canCopy label="Exit node" value={exitNode ? 'Yes' : 'No'} />
      )}
      {offeredNetworks.length > 0 ? (
        <FactRow canCopy label="Offers networks" value={offeredNetworks.join(', ')} />
      ) : null}
      {joinedAt ? (
        <FactRow canCopy label="In the tailnet since" value={fullTime(joinedAt, now)} />
      ) : null}
      <FactRow
        canCopy
        label="Key expires"
        value={keyExpiresAt ? fullTime(keyExpiresAt, now) : 'Never'}
      />
    </FactSection>
  );
}

export function TailnetSection(props: TailnetProps) {
  const [open, setOpen] = useState(false);
  return (
    <YStack gap="$3">
      <Button look="ghost" minH={44} aria-expanded={open} onPress={() => setOpen(!open)}>
        {open ? 'Hide Tailscale facts' : 'Show Tailscale facts'}
      </Button>
      <Reveal open={open} inGap="$3">
        <TailnetFacts {...props} />
      </Reveal>
    </YStack>
  );
}
