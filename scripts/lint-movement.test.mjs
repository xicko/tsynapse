import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

const root = fileURLToPath(new URL('..', import.meta.url));
const page = 'apps/mobile/src/navigation/fading.tsx';
const calm = "import { useReducedMotion } from 'react-native-reanimated';";

const refused = {
  'the movement of React Native itself': "import { Animated } from 'react-native';",
  'the old way back to JavaScript': "import { runOnJS } from 'react-native-reanimated';",
  'a finger that JavaScript follows': 'usePanGesture({ disableReanimated: true });',
  'a height': "const style = { transitionProperty: ['opacity', 'height'] };",
  'a margin of a browser': "const style = { transitionProperty: 'margin-left' };",
  'everything at once': "const style = { transitionProperty: 'all' };",
  'a part that does not say what moves': '<View animation="quick" />;',
  'a width of a part': `<View animation="quick" animateOnly={['width']} />;`,
  'time that nobody asked for': 'const style = { transitionDuration: 200 };',
  'a picture that always fades': '<Image transition={200} />;',
  'a list that always glides': 'list.scrollToEnd({ animated: true });',
  'a page that always fades': "const options = { animation: 'fade' };",
  'a radio button by hand': `<View role={several ? 'checkbox' : 'button'} />;`,
  'a fold by hand': '<Button aria-expanded={open} />;',
  'a part that opens with a jump': '<YStack gap="$2"><Reveal open={open}>{text}</Reveal></YStack>;',
  'a part of a section that opens with a jump':
    '<Section label={label}><Reveal open={open}>{text}</Reveal></Section>;',
  'asking behind another page': 'useQuery({ queryKey, refetchInterval: 5_000 });',
};

const allowed = {
  'a fade': `${calm} const style = { transitionProperty: 'opacity', transitionDuration: 200 };`,
  'a part that says what moves': `<View animation="quick" animateOnly={['transform']} />;`,
  'a list that glides when it may': 'list.scrollToEnd({ animated: !isCalm });',
  'a part that knows the gap around it':
    '<YStack gap="$2"><Reveal open={open} inGap="$2">{text}</Reveal></YStack>;',
  'a part without a gap around it': '<YStack><Reveal open={open}>{text}</Reveal></YStack>;',
  'asking while the page is seen':
    'useQuery({ queryKey, enabled: use(PageIsShown), refetchInterval: 5_000 });',
  'asking without the live connection':
    'useQuery({ queryKey, refetchInterval: usePollingWithoutEvents(5_000) });',
  'a group that is no choice': '<View role="group" />;',
  'a page that fades when it may': "const options = { animation: isCalm ? 'none' : 'fade' };",
};

const { languageOptions, rules } = await new ESLint({ cwd: root }).calculateConfigForFile(page);
const config = {
  files: ['**/*.tsx'],
  languageOptions: {
    parser: languageOptions.parser,
    parserOptions: { ecmaFeatures: { jsx: true } },
  },
  rules: { 'no-restricted-syntax': rules['no-restricted-syntax'] },
};
const faultsOf = (code) => new Linter().verify(code, [config], { filename: page });

for (const [name, code] of Object.entries(refused)) {
  test(`lint refuses ${name}`, () => {
    const faults = faultsOf(code);
    assert.equal(faults.length, 1);
    assert.equal(faults[0].ruleId, 'no-restricted-syntax');
  });
}

for (const [name, code] of Object.entries(allowed)) {
  test(`lint allows ${name}`, () => assert.deepEqual(faultsOf(code), []));
}
