import { execFile } from 'node:child_process';
import { setTimeout as wait } from 'node:timers/promises';

const attempts = 3;
const patience = 60_000;
const pause = 3_000;
const lost = /timeout|timed out|connection|EOF|TLS|no such host|HTTP 5\d\d/i;
const wanted =
  'author,baseRefName,body,headRefName,headRefOid,isCrossRepository,isDraft,mergeCommit,number,state,title';

export function openGitHub({ folder, environment, between = pause }) {
  const once = (given) =>
    new Promise((resolve, reject) => {
      const options = { cwd: folder, env: environment, timeout: patience };
      execFile('gh', given, options, (error, output, problem) => {
        if (!error) return resolve(output);
        const reason = problem.trim().split('\n').at(-1) || error.message;
        reject(new Error(`gh ${given.slice(0, 2).join(' ')}: ${reason}`));
      });
    });
  const ask = async (...given) => {
    for (let left = attempts - 1; ; left -= 1) {
      try {
        return await once(given);
      } catch (error) {
        if (left === 0 || !lost.test(error.message)) throw error;
        await wait(between);
      }
    }
  };
  const read = async (number) =>
    JSON.parse(await ask('pr', 'view', String(number), '--json', wanted));

  return {
    read,

    async readIssue(number) {
      const given = ['api', `repos/{owner}/{repo}/issues/${number}`];
      const { title, body } = JSON.parse(await ask(...given));
      return `${title}\n${body ?? ''}`;
    },

    async note(commit, description) {
      const fields = { state: 'success', context: 'gate', description: description.slice(0, 140) };
      const given = Object.entries(fields).flatMap(([name, value]) => ['-f', `${name}=${value}`]);
      await ask('api', '--silent', `repos/{owner}/{repo}/statuses/${commit}`, ...given);
    },

    async merge(number, commit, { subject, body }) {
      const given = ['pr', 'merge', String(number), '--merge', '--match-head-commit', commit];
      const problem = await ask(...given, '--subject', subject, '--body', body).then(
        () => undefined,
        (error) => error,
      );
      const { state, mergeCommit } = await read(number);
      if (state === 'MERGED') return mergeCommit.oid;
      throw problem ?? new Error(`#${number} is still ${state.toLowerCase()} after the merge`);
    },
  };
}
