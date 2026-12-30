import { languageOfText } from './language-of-text';

const expected = ['en', 'ru'];

test.each([
  [
    'en',
    'All 14 tests pass now. The hub reads the settings file once and keeps it, so a restart takes less time.',
  ],
  ['en', 'Rebased onto main, no conflicts. eslint, tsc, jest: 0 errors.'],
  ['mn', 'Бүх тест амжилттай боллоо. Төв тохиргооны файлыг нэг удаа уншаад хадгална.'],
  ['mn', 'Би feat/example branch дээр commit хийж push хийлээ. README.md файлд мөр нэмсэн.'],
  ['ru', 'Все тесты прошли успешно. Я отправил ветку и оставил старую функцию.'],
  [
    'de',
    'Alle Tests laufen jetzt durch. Ich habe den Zweig hochgeladen und die alte Funktion behalten.',
  ],
  ['ja', 'テストはすべて成功しました。ブランチをpushしました。'],
])('knows an answer in "%s"', async (language, text) => {
  await expect(languageOfText(text, expected)).resolves.toBe(language);
  await expect(languageOfText(text, ['mn', ...expected])).resolves.toBe(language);
});

test('text without letters is read in English, and unknown letters are not read at all', async () => {
  await expect(languageOfText('', expected)).resolves.toBe('en');
  await expect(languageOfText('Fixed.', expected)).resolves.toBe('en');
  await expect(
    languageOfText('ყველა ტესტი წარმატებით დასრულდა', expected),
  ).resolves.toBeUndefined();
});
