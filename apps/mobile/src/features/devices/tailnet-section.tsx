import { t } from '@lingui/core/macro';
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
            label={address.includes(':') ? t`IPv6 address` : t`IPv4 address`}
            icon="address"
            value={address}
          />
        ))}
      <FactRow canCopy label={t`Full name`} icon="fullName" value={name} />
      <FactRow canCopy label={t`Hostname`} icon="hostname" value={hostname} />
      <FactRow canCopy label="ID" icon="hash" value={id} />
      {ownerLogin ? <FactRow canCopy label={t`Owner`} icon="owner" value={ownerLogin} /> : null}
      {tags.length > 0 ? (
        <FactRow canCopy label={t`Tags`} icon="tailnetTags" value={tags.join(', ')} />
      ) : null}
      {exitNode === undefined ? null : (
        <FactRow canCopy label={t`Exit node`} icon="exitNode" value={exitNode ? t`Yes` : t`No`} />
      )}
      {offeredNetworks.length > 0 ? (
        <FactRow
          canCopy
          label={t`Offers networks`}
          icon="networks"
          value={offeredNetworks.join(', ')}
        />
      ) : null}
      {joinedAt ? (
        <FactRow
          canCopy
          label={t`In the tailnet since`}
          icon="since"
          value={fullTime(joinedAt, now)}
        />
      ) : null}
      <FactRow
        canCopy
        label={t`Key expires`}
        icon="expires"
        value={keyExpiresAt ? fullTime(keyExpiresAt, now) : t`Never`}
      />
    </FactSection>
  );
}

export function TailnetSection(props: TailnetProps) {
  return (
    <Fold head={t`Tailscale facts`}>
      <TailnetFacts {...props} />
    </Fold>
  );
}
