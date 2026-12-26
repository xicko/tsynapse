export async function removeBranch({ git, branch, commit }) {
  const local = `refs/heads/${branch}`;
  const tip = await git('rev-parse', '--verify', '--quiet', local).catch(() => undefined);
  if (!tip) return undefined;
  const folder = await git('for-each-ref', '--format=%(worktreepath)', local);
  if (folder) return `the branch ${branch} stays here: it is checked out in ${folder}`;
  const isMerged = await git('merge-base', '--is-ancestor', tip, commit).then(
    () => true,
    () => false,
  );
  if (!isMerged) return `the branch ${branch} stays here: it has commits that are not merged`;
  await git('branch', '--quiet', '-D', '--', branch);
  return `the branch ${branch} is removed here`;
}
