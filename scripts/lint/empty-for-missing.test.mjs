import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { after, describe, it } from 'node:test';
import { fileURLToPath } from 'node:url';

import { RuleTester } from 'eslint';
import { parser } from 'typescript-eslint';

import { emptyForMissing, tellThemselves } from './empty-for-missing.mjs';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.afterAll = after;

const tester = new RuleTester({
  languageOptions: { parser, parserOptions: { ecmaFeatures: { jsx: true } } },
});
const inPage = (code) => `function Page() {\n${code}\n}`;
const hidden = (code) => ({ code: inPage(code), errors: [{ messageId: 'hidden' }] });

tester.run('empty-for-missing', emptyForMissing['empty-for-missing'], {
  valid: [
    "const query = useNodes(); const { data = [] } = query; useTellMissing(query, 'computers');",
    "const query = useNodes(); useTellMissing(query, 'computers'); return query.data ?? [];",
    'const { data = [], isPending, isError } = useJobs();',
    'const { data = [], error } = useJobs();',
    'const query = useJobs(); return query.isError ? failed : (query.data ?? []);',
    'const query = useJobs(); return <QueryView query={query}>{(query.data ?? []).map(row)}</QueryView>;',
    'const { data } = useJobs(); return data;',
    'const { data = none } = useJobs();',
    'const { data: fresh = [] } = await refetch();',
    'return kept.flatMap(([, data]) => data ?? []);',
    'const { items = [] } = useJobs();',
    'const { data = [] } = useOpenTodos();',
  ].map(inPage),
  invalid: [
    'const { data = [] } = useJobs();',
    'const { data: jobs = [], isPending } = useJobs();',
    'const { data: apps = [] } = useQuery({ queryKey, queryFn });',
    'return useJobs().data ?? [];',
    'const { data } = useJobs(); return (data ?? []).map(row);',
    'const query = useJobs(); const { data = [] } = query;',
    'const query = useJobs(); return query.isPending ? 1 : (query.data ?? []);',
    'const query = useJobs(); return useMemo(() => query.data ?? [], [query.data]);',
  ].map(hidden),
});

const source = fileURLToPath(new URL('../../apps/mobile/src', import.meta.url));

for (const name of tellThemselves) {
  it(`${name} tells by itself when it fails`, () => {
    const found = execFileSync('git', ['grep', '-h', '-A', '20', `export function ${name}(`], {
      cwd: source,
      encoding: 'utf8',
    });
    const [body] = found.split('\n}');
    assert.match(body, /useTellMissing\(/);
  });
}
