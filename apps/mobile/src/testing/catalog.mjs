import { formatter } from '@lingui/format-po';

const { parse } = formatter();

export default {
  process(source, filename) {
    const entries = Object.entries(parse(source, { locale: 'mn', sourceLocale: 'en', filename }));
    const messages = entries.map(([id, { message, translation }]) => [id, translation || message]);
    return {
      code: `module.exports = ${JSON.stringify({ messages: Object.fromEntries(messages) })};`,
    };
  },
};
