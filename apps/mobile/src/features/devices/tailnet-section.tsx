import type { Device } from '@tsynapse/api';
import { Fold } from '@tsynapse/ui/show/fold';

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
            icon="address"
            value={address}
          />
        ))}
      <FactRow canCopy label="Full name" icon="fullName" value={name} />
      <FactRow canCopy label="Hostname" icon="hostname" value={hostname} />
      <FactRow canCopy label="ID" icon="hash" value={id} />
      {ownerLogin ? <FactRow canCopy label="Owner" icon="owner" value={ownerLogin} /> : null}
      {tags.length > 0 ? (
        <FactRow canCopy label="Tags" icon="tailnetTags" value={tags.join(', ')} />
      ) : null}
      {exitNode === undefined ? null : (
        <FactRow canCopy label="Exit node" icon="exitNode" value={exitNode ? 'Yes' : 'No'} />
      )}
      {offeredNetworks.length > 0 ? (
        <FactRow
          canCopy
          label="Offers networks"
          icon="networks"
          value={offeredNetworks.join(', ')}
        />
      ) : null}
      {joinedAt ? (
        <FactRow
          canCopy
          label="In the tailnet since"
          icon="since"
          value={fullTime(joinedAt, now)}
        />
      ) : null}
      <FactRow
        canCopy
        label="Key expires"
        icon="expires"
        value={keyExpiresAt ? fullTime(keyExpiresAt, now) : 'Never'}
      />
    </FactSection>
  );
}

export function TailnetSection(props: TailnetProps) {
  return (
    <Fold head="Tailscale facts">
      <TailnetFacts {...props} />
    </Fold>
  );
}
