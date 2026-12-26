import type { Device } from '@tsynapse/api';
import { SheetManager } from '@tsynapse/ui/sheets';

import { openSheet } from '@/sheets/open-sheet';
import { fullTime } from '@/time/format-time';

import { adbAddress, isAndroid, isComputer, mainAddress, tailnetNameOf } from './device-facts';
import { besideOf, placeName, wayTo } from './device-place';
import { useDevices } from './devices-queries';
import { FactRow, FactSection } from './fact-section';
import { macAddressOf, originOfMacAddress } from './mac-address';

type DeviceProps = { readonly device: Device };
type NetworkProps = DeviceProps & { readonly now: number };

function Place({ device, now }: NetworkProps) {
  const { data: devices } = useDevices();
  const { id: deviceId, place, online } = device;
  if (!place) return null;
  const beside = devices && besideOf(device, devices).join(', ');
  const name = placeName(place);
  return (
    <>
      {name ? (
        <FactRow
          label={online ? 'Place' : 'Last place'}
          value={name}
          onChange={() => void openSheet('place-sheet', { deviceId })}
        />
      ) : null}
      <FactRow
        canCopy
        label={online ? 'Local address' : 'Last local address'}
        value={place.address}
      />
      {online ? null : <FactRow canCopy label="Last there" value={fullTime(place.seenAt, now)} />}
      <FactRow
        canCopy={Boolean(beside)}
        label="On the same network"
        value={beside === '' ? 'None of your devices' : beside}
      />
    </>
  );
}

function MacAddress({ device }: DeviceProps) {
  const address = macAddressOf(device);
  const origin = originOfMacAddress(device);
  return (
    <>
      <FactRow
        canCopy={address !== undefined}
        label="MAC address"
        value={address ?? 'Not known yet'}
      />
      {origin ? <FactRow label="MAC address from" value={origin} /> : null}
    </>
  );
}

export function NetworkSection({ device, now }: NetworkProps) {
  const address = mainAddress(device);
  const way = wayTo(device);
  return (
    <FactSection title="Network">
      {address ? <FactRow canCopy label="Tailscale address" value={address} /> : null}
      <FactRow canCopy label="Short name" value={tailnetNameOf(device)} />
      <Place device={device} now={now} />
      {way ? <FactRow canCopy label="Connection" value={way} /> : null}
      {isAndroid(device) ? (
        <FactRow
          canCopy={adbAddress(device) !== undefined}
          label="ADB"
          value={adbAddress(device) ?? 'Not set'}
        />
      ) : null}
      {isComputer(device) && !device.hostsHub ? <MacAddress device={device} /> : null}
    </FactSection>
  );
}
