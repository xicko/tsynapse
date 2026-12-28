import { t } from '@lingui/core/macro';
import type { Device, Node } from '@tsynapse/api';

import { useNodes } from '@/features/nodes/nodes-queries';
import { PhoneTrouble } from '@/features/services/phone-trouble';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { showItem, useShownItem } from '@/navigation/details/shown-item';
import { GroupedList } from '@/queries/grouped-list';
import { useTellMissing } from '@/queries/missing-parts';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { ownerOf } from './device-facts';
import { deviceGroups } from './device-groups';
import { DeviceRow } from './device-row';
import { DevicePage } from './device-screen';
import { DevicesHeader } from './devices-header';
import { useDevices } from './devices-queries';
import { DevicesShape } from './devices-shape';
import { GoneComputerRow } from './gone-computer';

const isNode = (listed: Device | Node): listed is Node => 'capabilities' in listed;

const noDevice = {
  title: t`Choose a device`,
  message: t`Its details and controls appear here.`,
};
const noDevices = {
  title: t`No devices yet`,
  message: t`The hub lists every device on your tailnet once it can reach Tailscale.`,
};

export function DevicesScreen() {
  const query = useDevices();
  const now = useNow();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const devices = query.data;
  const nodes = useNodes();
  useTellMissing(nodes, t`computers that left the tailnet`);
  const gone = (nodes.data ?? []).filter(({ leftTailnet }) => leftTailnet);
  const own = devices?.find(({ current }) => current);
  const { shown, isShown } = useShownItem();

  return (
    <ListAndDetails
      shown={shown}
      nothing={noDevice}
      details={(id) => <DevicePage deviceId={id} leave={() => showItem(undefined)} />}
    >
      <PhoneTrouble />
      <GroupedList<Device | Node>
        query={query}
        above={
          devices && devices.length > 0 ? (
            <DevicesHeader
              devices={devices}
              hasComputers={nodes.data?.length !== 0}
              refreshing={refreshing}
              onRefresh={refresh}
            />
          ) : undefined
        }
        loading={t`Fetching devices…`}
        shape={<DevicesShape />}
        failed={t`Failed to load devices`}
        empty={noDevices}
        keyOf={(device) => device.id}
        groupsOf={() => [
          ...deviceGroups(devices ?? []),
          { label: t`No longer on the tailnet`, items: gone },
        ]}
        renderItem={(listed) =>
          isNode(listed) ? (
            <GoneComputerRow node={listed} now={now} shown={isShown(listed.id)} />
          ) : (
            <DeviceRow
              device={listed}
              usualOwner={own && ownerOf(own)}
              now={now}
              shown={isShown(listed.id)}
            />
          )
        }
      />
    </ListAndDetails>
  );
}
