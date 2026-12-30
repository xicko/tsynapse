import { RuleTester } from 'eslint';
import { readFileSync } from 'node:fs';
import { after, describe, it } from 'node:test';
import typescript from 'typescript';
import { parser } from 'typescript-eslint';

import { noBareValues } from './no-bare-values.mjs';

const file = new URL('../../packages/ui/src/theme/values.json', import.meta.url);
const values = JSON.parse(readFileSync(file, 'utf8'));

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.afterAll = after;

const tester = new RuleTester({
  languageOptions: {
    parser,
    parserOptions: { ecmaFeatures: { jsx: true } },
  },
});
const rules = noBareValues(values);
const drawn = (code) => `import { Text, View, styled } from 'tamagui';\n${code}`;

function check(name, { right, wrong }) {
  tester.run(name, rules[name], {
    valid: right.map(drawn),
    invalid: wrong.map(([code, message, output]) => ({
      code: drawn(code),
      errors: [{ message }],
      output: output ? drawn(output) : null,
    })),
  });
}

const isNoStep = (value, name, near) =>
  `${value} is no step of the scale for "${name}". The nearest are ${near}. If it has to be ${value}, write oneOff(${value}, 'why it has to be this').`;

check('space', {
  right: [
    '<View p="$3" mt={0} />',
    'const answer = { top: 12, left: 40 };',
    "const room = oneOff(100, 'a list ends with room for the thumb');\n<View pb={room} />",
    '<View pl={indent * 2} />',
    '<View pt={insets.top + 2 * edge} />',
    '<View pt={insets.top + scale.space[2]} />',
    '<View pl={place[2] - scroll} />',
  ],
  wrong: [
    ['<View p={12} />', '12 has a name for "p": $3.', '<View p="$3" />'],
    [
      '<View marginInlineStart={12} />',
      '12 has a name for "marginInlineStart": $3.',
      '<View marginInlineStart="$3" />',
    ],
    ['<View mt={-4} />', '-4 has a name for "mt": $-1.', '<View mt="$-1" />'],
    [
      '<View gap={isWide ? 8 : 0} />',
      '8 has a name for "gap": $2.',
      "<View gap={isWide ? '$2' : 0} />",
    ],
    ['const room = 12;\n<View p={room} />', '12 has a name for "p": $3.'],
    ['<View pt={insets.top + 8} />', '8 has a name for "pt": scale.space[2].'],
    ['<View pb={16 + (isLast ? bottom : 0)} />', '16 has a name for "pb": scale.space[4].'],
    ['<View pb={Math.max(bottom, 12)} />', '12 has a name for "pb": scale.space[3].'],
    ['<View pr={44} />', isNoStep(44, 'pr', '$7 (40) and $8 (48)')],
    [
      "const Frame = styled(View, { px: 16, name: 'Frame' });",
      '16 has a name for "px": $4.',
      "const Frame = styled(View, { px: '$4', name: 'Frame' });",
    ],
    [
      '<Animated.View style={{ paddingTop: 12 }} />',
      '12 has a name for "paddingTop": scale.space[3].',
    ],
  ],
});

check('size', {
  right: ['<View minH="$true" />', 'const frame = { width: 1920, height: 1080 };'],
  wrong: [
    ['<View minH={44} />', '44 has a name for "minH": $true.', '<View minH="$true" />'],
    [
      '<View maxW={420} />',
      '420 has a name for "maxW": $width.narrow.',
      '<View maxW="$width.narrow" />',
    ],
    ['<Svg width={44} />', '44 has a name for "width": scale.size.true.'],
    ['<GivingWay tallest={240} />', '240 has a name for "tallest": scale.width.short.'],
    ['<View minH={50} />', isNoStep(50, 'minH', '$8 (48) and $row (52)')],
  ],
});

check('icon', {
  right: ['<View size="$icon.small" />', 'const page = { size: 100 };'],
  wrong: [
    [
      '<View size={18} />',
      '18 has a name for "size": $icon.standard.',
      '<View size="$icon.standard" />',
    ],
    ['<View size={16} />', isNoStep(16, 'size', '$icon.small (14) and $icon.standard (18)')],
  ],
});

check('opacity', {
  right: [
    '<View opacity={1} />',
    '<View opacity={shown ? 1 : 0} />',
    '<View opacity={faded.off} />',
  ],
  wrong: [
    [
      '<View pressStyle={{ opacity: 0.6 }} />',
      "Say what the opacity 0.6 means: faded.off (0.45), faded.waiting (0.6), faded.pressed (0.7), faded.past (0.7), faded.hovered (0.85). If it is none of these, write oneOff(0.6, 'why it has to be this').",
    ],
  ],
});

check('shadow', {
  right: ['<View boxShadow={shadow.menu} />'],
  wrong: [
    [
      '<View boxShadow="0 1px 2px rgba(0, 0, 0, 0.1)" />',
      'Use a shadow with a name: shadow.raised, shadow.hint, shadow.menu, shadow.dialog.',
    ],
  ],
});

const isRaw = (color) =>
  `${color} is a raw colour. Use a name of the theme, such as $textMuted, which fits light and dark. If it has to be this one, write oneOff('${color}', 'why it has to be this').`;

check('color', {
  right: [
    '<View bg="$surface" borderColor="transparent" />',
    "const ink = oneOff('#000000', 'a camera reads dark on light');",
    "const issue = 'see #645 for more';",
  ],
  wrong: [
    ['<View bg="#fff" />', isRaw('#fff')],
    ['<View bg="white" />', isRaw('white')],
    ["const tones = { calm: '#0e0f13' };", isRaw('#0e0f13')],
  ],
});

const useTheFont =
  'Use codeStyle or codeFont of @tsynapse/ui, in a web view codeFont of @tsynapse/ui/plain.';

check('code-font', {
  right: ['<Text style={codeStyle} />', '<Text fontFamily="$body" />'],
  wrong: [
    ['<Text fontFamily="monospace" />', useTheFont],
    ["const letters = { ios: 'Menlo' };", useTheFont],
  ],
});

check('one-off', {
  right: [
    "oneOff(232, 'a camera reads it from an arm away');",
    "withoutPicture('an answer is only words');",
  ],
  wrong: [
    ['oneOff(232);', 'Say in a few words why oneOff is needed here.'],
    ["oneOff(232, 'needed');", 'Say in a few words why oneOff is needed here.'],
    ["withoutPicture('none');", 'Say in a few words why withoutPicture is needed here.'],
  ],
});

const sizes = "export const beside = 12;\nexport const head = oneOff(36, 'lines need the room');";

function checkAcross(name, errors) {
  const filename = '/page.tsx';
  const code = drawn(`import { ${name} } from './sizes';\n<View pt={${name}} />`);
  const files = { [filename]: code, '/sizes.ts': sizes };
  const host = {
    ...typescript.createCompilerHost({}),
    fileExists: (file) => file in files,
    getSourceFile: (file, target) =>
      files[file] && typescript.createSourceFile(file, files[file], target, true),
  };
  const options = {
    jsx: typescript.JsxEmit.Preserve,
    module: typescript.ModuleKind.ESNext,
    moduleResolution: typescript.ModuleResolutionKind.Bundler,
    noLib: true,
  };
  const programs = [typescript.createProgram(Object.keys(files), options, host)];
  const page = { code, filename, languageOptions: { parserOptions: { programs } } };
  tester.run(`space of ${name}`, rules.space, {
    valid: errors.length === 0 ? [page] : [],
    invalid: errors.length > 0 ? [{ ...page, errors }] : [],
  });
}

checkAcross('beside', [{ message: '12 has a name for "pt": $3.' }]);
checkAcross('head', []);
