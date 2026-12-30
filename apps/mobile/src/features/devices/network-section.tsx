import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { useTellMissing } from '@/queries/missing-parts';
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
  const query = useDevices();
  const { data: devices } = query;
  const { id: deviceId, place, online } = device;
  useTellMissing(query, t`devices`, place !== undefined);
  if (!place) return null;
  const beside = devices && besideOf(device, devices).join(', ');
  const name = placeName(place);
  return (
    <>
      {name ? (
        <FactRow
          label={online ? t`Place` : t`Last place`}
          icon="place"
          value={name}
          onChange={() => void openSheet('place-sheet', { deviceId })}
        />
      ) : null}
      <FactRow
        canCopy
        label={online ? t`Local address` : t`Last address`}
        icon="localAddress"
        value={place.address}
      />
      {online ? null : (
        <FactRow
          canCopy
          label={t`Last there`}
          icon="wasThere"
          value={fullTime(place.seenAt, now)}
        />
      )}
      <FactRow
        canCopy={Boolean(beside)}
        label={t`Same network`}
        icon="nearby"
        value={beside === '' ? t`None of your devices` : beside}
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
        label="MAC"
        icon="macAddress"
        value={address ?? t`Not known yet`}
      />
      {origin ? <FactRow label={t`MAC from`} icon="origin" value={origin} /> : null}
    </>
  );
}

const adbState = ({ wirelessDebuggingIsOff }: Device) =>
  wirelessDebuggingIsOff ? t`Wireless debugging is off` : t`Not set`;

export function NetworkSection({ device, now }: NetworkProps) {
  const address = mainAddress(device);
  const way = wayTo(device);
  return (
    <FactSection title={t`Network`}>
      {address ? <FactRow canCopy label={t`Tailscale IP`} icon="address" value={address} /> : null}
      <FactRow canCopy label={t`Short name`} icon="rename" value={tailnetNameOf(device)} />
      <Place device={device} now={now} />
      {way ? <FactRow canCopy label={t`Connection`} icon="connection" value={way} /> : null}
      {isAndroid(device) ? (
        <FactRow
          canCopy={adbAddress(device) !== undefined}
          label="ADB"
          icon="adb"
          value={adbAddress(device) ?? adbState(device)}
        />
      ) : null}
      {isComputer(device) && !device.hostsHub ? <MacAddress device={device} /> : null}
    </FactSection>
  );
}
