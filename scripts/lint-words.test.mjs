import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

const root = fileURLToPath(new URL('..', import.meta.url));
const eslint = new ESLint({ cwd: root });

const places = [
  'apps/mobile/src/features/nodes/capabilities.ts',
  'apps/mobile/src/features/later/later-sheet.tsx',
  'apps/mobile/src/navigation/sidebar.tsx',
  'packages/ui/src/components/reveal.tsx',
  'packages/ui/src/components/slider.tsx',
  'packages/ui/src/motion/rolling-rows.tsx',
];

const refused = {
  'the name of the program': "const text = 'Run tsyn node on a computer';",
  'the word of the code for a computer': "const text = 'Its node reads this';",
  'the program in a sentence': 'const text = `Update tsyn on ${computer}.`;',
  'a setting of the hub': '<Text>Add it to TSYN_TRUSTED_NODES</Text>;',
  'what an older hub cannot do':
    "const text = 'It runs an older version of tsynapse, which has none.';",
  'a failure that begins with the thing': "const title = 'The file could not be opened';",
  'news of an old hub in its own words': '<EmptyState title="The hub needs an update" />;',
  'a text of three lines':
    "const text = 'The hub finds this out from the network of the phone, without its location. It keeps only what is true now, and it has no history.';",
  'a paragraph in a page':
    '<Text>On a phone, turn on Tailscale, point the camera at this code and open the link. The desktop app finds the hub by itself, without a code.</Text>;',
  'capitals in a title': '<Row title="Change Hub Address" />;',
  'capitals in a button': '<Button>Copy as Text</Button>;',
  'capitals beside a name': "const title = 'Open Tailscale Settings';",
  'two lines below a switch':
    '<SwitchRow label="Wake" hint="Lets this hub turn on computers that sleep" />;',
  'a word that is chosen inside a sentence':
    'const text = t`The agent ${{ state: isOver ? t`is done` : t`works` }} on desk`;',
  'a word inside a sentence for a name that is not known':
    "const text = t`Waits for ${name ?? 'a computer'} now`;",
  'the end of a sentence only at times':
    "const text = t`It counts today${lasts ? ', and then for this session' : ''}.`;",
  'one and many chosen by hand':
    'const text = count === 1 ? t`1 file waits` : t`${count} files wait`;',
  'one word for one and many inside a sentence':
    "const text = t`Delete ${plural(count, { one: '# file', other: '# files' })} now`;",
  'two lines below a row, put together':
    '<Row title="Agents" detail={isOn ? undefined : `What ${name} may do, and what it tells you in the morning`} />;',
};

const allowed = {
  'a choice between whole sentences':
    'const text = isOver ? t`${agent} is done on desk` : t`${agent} works on desk`;',
  'a sentence for each number':
    "const text = plural(count, { one: '# file waits', other: '# files wait' });",
  'a sign that is chosen in an address': "const address = `/files${id ? '/' : ''}${id}`;",
  'a choice for one that is no text': 'const next = count === 1 ? files[0] : undefined;',
  'a command that somebody types': "const text = 'To use this app instead, run tsyn uninstall.';",
  'an address of the hub': "const text = 'Open http://hub/nodes there.';",
  'an address that is long':
    "const text = 'https://example.com/workspaces/acme/projects/launch/docs/9f8e7d6c5b4a?tab=comments&filter=unresolved&sort=newest&page=2';",
  'one line below a switch':
    '<SwitchRow label="Sum up" hint="The texts go to Anthropic or OpenAI" />;',
  'the names of other programs': "const label = 'Approvals during Do Not Disturb';",
  'a name in letters of its own': "const label = 'Open on GitHub over Wi-Fi with ADB';",
  'a failure that begins with "Could not"': "const title = 'Could not open the file';",
  'a failure in the middle of a sentence':
    'const text = `On the hub, because ${name} could not be reached directly.`;',
  'the name of a page in a sentence': "const text = 'Add one with the plus under Devices.';",
  'the name that people know': "const text = 'tsynapse does not answer there.';",
};

async function faultsIn(place, code) {
  const { languageOptions, rules } = await eslint.calculateConfigForFile(place);
  const parser = { parser: languageOptions.parser, parserOptions: { ecmaFeatures: { jsx: true } } };
  const config = {
    files: ['**/*.{ts,tsx}'],
    languageOptions: parser,
    rules: { 'no-restricted-syntax': rules['no-restricted-syntax'] },
  };
  return new Linter().verify(code, [config], { filename: 'text.tsx' });
}

for (const [name, code] of Object.entries(refused)) {
  test(`a text of the app has not ${name}`, async () => {
    for (const place of places) assert.equal((await faultsIn(place, code)).length, 1, place);
  });
}

for (const [name, code] of Object.entries(allowed)) {
  test(`a text of the app may have ${name}`, async () => {
    for (const place of places) assert.deepEqual(await faultsIn(place, code), [], place);
  });
}

test('a test may repeat what an older hub says', async () => {
  const code = "const detail = 'the node is not connected';";
  assert.deepEqual(await faultsIn('apps/mobile/src/features/nodes/trust.test.tsx', code), []);
});
