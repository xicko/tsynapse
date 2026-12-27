import type { Device } from '@tsynapse/api';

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
          icon="place"
          value={name}
          onChange={() => void openSheet('place-sheet', { deviceId })}
        />
      ) : null}
      <FactRow
        canCopy
        label={online ? 'Local address' : 'Last local address'}
        icon="localAddress"
        value={place.address}
      />
      {online ? null : (
        <FactRow canCopy label="Last there" icon="wasThere" value={fullTime(place.seenAt, now)} />
      )}
      <FactRow
        canCopy={Boolean(beside)}
        label="On the same network"
        icon="nearby"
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
        icon="macAddress"
        value={address ?? 'Not known yet'}
      />
      {origin ? <FactRow label="MAC address from" icon="origin" value={origin} /> : null}
    </>
  );
}

export function NetworkSection({ device, now }: NetworkProps) {
  const address = mainAddress(device);
  const way = wayTo(device);
  return (
    <FactSection title="Network">
      {address ? (
        <FactRow canCopy label="Tailscale address" icon="address" value={address} />
      ) : null}
      <FactRow canCopy label="Short name" icon="rename" value={tailnetNameOf(device)} />
      <Place device={device} now={now} />
      {way ? <FactRow canCopy label="Connection" icon="connection" value={way} /> : null}
      {isAndroid(device) ? (
        <FactRow
          canCopy={adbAddress(device) !== undefined}
          label="ADB"
          icon="adb"
          value={adbAddress(device) ?? 'Not set'}
        />
      ) : null}
      {isComputer(device) && !device.hostsHub ? <MacAddress device={device} /> : null}
    </FactSection>
  );
}
