import { t } from '@lingui/core/macro';

import { Notice } from '@/components/notice';

const words: Readonly<Record<string, string>> = {
  becomes_root: t`Runs with all rights of the computer`,
  deletes_elsewhere: t`Deletes outside of its folder`,
  drops_work: t`Drops changes that were not saved in Git`,
  rewrites_remote: t`Overwrites a branch for everybody`,
  drops_data: t`Deletes a database or its data`,
  writes_disk: t`Writes directly to a disk`,
  turns_off: t`Turns the computer off`,
};

export function DangerNotice({ dangers = [] }: { readonly dangers?: readonly string[] }) {
  if (dangers.length === 0) return null;
  const reasons = dangers.flatMap((danger) => words[danger] ?? []);
  return <Notice title={t`A dangerous step`} message={reasons.join('\n') || undefined} />;
}
