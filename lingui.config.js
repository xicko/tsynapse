import { formatter } from '@lingui/format-po';

export default {
  sourceLocale: 'en',
  locales: ['mn'],
  descriptorFields: 'message',
  format: formatter({ lineNumbers: false }),
  catalogs: [
    {
      path: '<rootDir>/apps/mobile/src/language/{locale}',
      include: ['<rootDir>/apps/mobile/src', '<rootDir>/packages/ui/src'],
      exclude: ['**/*.test.*', '**/testing/**'],
    },
  ],
};
