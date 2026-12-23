import { defineConfig, globalIgnores } from 'eslint/config';
import expo from 'eslint-config-expo/flat.js';
import typescript from 'typescript-eslint';

const typescriptFiles = ['**/*.{ts,tsx}'];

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
    rules: { 'no-console': 'error' },
  },
  { files: ['**/scripts/**'], rules: { 'no-console': 'off' } },
  {
    files: ['**/*.test.tsx'],
    rules: {
      'no-restricted-syntax': [
        'error',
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
