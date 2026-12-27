import { t } from '@lingui/core/macro';
import type { Action } from '@tsynapse/api';

import { isComputer } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { whyNobodyWakes } from '@/features/devices/wake-help';
import { useJobs } from '@/features/jobs/jobs-queries';
import { kindLabel } from '@/features/jobs/job-text';
import { useTellMissing } from '@/queries/missing-parts';

import type { TargetKind } from './tag-words';

export type Target = {
  readonly id: string;
  readonly name: string;
  readonly detail: string | undefined;
};

export function useTargets(): Readonly<Record<TargetKind, readonly Target[] | undefined>> {
  const devicesQuery = useDevices();
  const jobsQuery = useJobs();
  useTellMissing(devicesQuery, t`computers`);
  useTellMissing(jobsQuery, t`jobs`);
  const { data: devices } = devicesQuery;
  const { data: jobs } = jobsQuery;
  return {
    wake: devices
      ?.filter((device) => isComputer(device) && !device.hostsHub)
      .map((device) => ({
        id: device.id,
        name: device.displayName,
        detail: whyNobodyWakes(device),
      })),
    'run-job': jobs?.map(({ id, name, kind }) => ({ id, name, detail: kindLabel(kind) })),
  };
}

export function actionOf(kind: TargetKind, targetId: string): Action {
  return kind === 'wake' ? { kind, deviceId: targetId } : { kind, jobId: targetId };
}

export function targetIdOf({ deviceId, jobId }: Action): string | undefined {
  return deviceId ?? jobId;
}
