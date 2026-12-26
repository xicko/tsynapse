import { defineConfig, globalIgnores } from 'eslint/config';
import expo from 'eslint-config-expo/flat.js';
import typescript from 'typescript-eslint';

const typescriptFiles = ['**/*.{ts,tsx}'];

const familiesOfComponents = {
  regex: String.raw`^\.\.?/(choices|content|dates|fields|popover|show)/`,
  message:
    'Every page loads this file at the start, so it takes nothing from a family of components.',
};
const looks = [
  {
    selector:
      'CallExpression:matches([callee.name=/^(withSpring|springify)$/], [callee.property.name=/^(withSpring|springify)$/])',
    message:
      'Nothing here moves like a spring. Use withTiming with motion and settle of @tsynapse/ui.',
  },
  {
    selector:
      "JSXOpeningElement:matches([name.name=/(Button|Tab|Choice|Segment|Chip)$/], [name.property.name=/(Button|Tab|Choice|Segment|Chip)$/]) > JSXAttribute[name.name='rounded'][value.value='$round']",
    message: "Buttons, tabs and choices have small corners. Use rounded='$4'.",
  },
];

export default defineConfig([
  globalIgnores(['**/dist/**', '**/.expo/**', '**/android/**', '**/ios/**', '**/*.d.ts']),
  expo,
  {
    files: typescriptFiles,
    extends: [typescript.configs.strictTypeChecked],
    languageOptions: { parserOptions: { projectService: true } },
    rules: {
      '@typescript-eslint/consistent-type-imports': 'error',
      '@typescript-eslint/no-confusing-void-expression': ['error', { ignoreArrowShorthand: true }],
      '@typescript-eslint/no-empty-object-type': [
        'error',
        { allowInterfaces: 'with-single-extends' },
      ],
      '@typescript-eslint/restrict-template-expressions': ['error', { allowNumber: true }],
      '@typescript-eslint/switch-exhaustiveness-check': 'error',
    },
  },
  {
    linterOptions: { reportUnusedDisableDirectives: 'error', noInlineConfig: true },
    rules: {
      'no-console': 'error',
      'no-restricted-syntax': ['error', ...looks],
    },
  },
  {
    files: [
      'packages/ui/src/{*,{components,hint,menu,motion,scrollbar,theme,toast}/**/*}.{ts,tsx}',
    ],
    rules: {
      'no-restricted-imports': ['error', { patterns: [familiesOfComponents] }],
    },
  },
  { files: ['**/scripts/**'], rules: { 'no-console': 'off' } },
  {
    files: ['**/*.test.tsx'],
    rules: {
      'no-restricted-syntax': [
        'error',
        ...looks,
        {
          selector:
            "CallExpression[callee.name='waitFor'] MemberExpression[property.name='toBeNull']",
          message:
            'Each failed try prints the whole screen, which takes seconds. Use .not.toBeOnTheScreen() here.',
        },
      ],
    },
  },
  { files: ['**/jest/**'], languageOptions: { globals: { jest: 'readonly' } } },
  {
    files: ['**/older-webkit.ts'],
    rules: { 'no-extend-native': ['error', { exceptions: ['Array'] }] },
  },
]);
