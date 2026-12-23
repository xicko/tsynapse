import { ApiError, type GroupMembership } from '@tsynapse/api';

import type { UploadRecord } from './transfer';

type InGroup = { readonly group?: GroupMembership };

function membershipOf({ group, folder }: UploadRecord): InGroup {
  if (!group) return {};
  const { key, name, count } = group;
  return { group: { key, name, count, ...(folder ? { folder } : {}) } };
}

function isAboutGroups(error: unknown): boolean {
  if (!(error instanceof ApiError) || error.status !== 422) return false;
  return error.problem?.errors?.some(({ location }) => location === 'body.group') ?? false;
}

export async function askWithGroup<Result>(
  record: UploadRecord,
  ask: (inGroup: InGroup) => Promise<Result>,
): Promise<Result> {
  try {
    return await ask(membershipOf(record));
  } catch (error) {
    if (!record.group || !isAboutGroups(error)) throw error;
    return ask({});
  }
}
