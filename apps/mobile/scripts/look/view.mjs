import { isShown, openPage } from '../all-pages/open-page.mjs';
import { whenStill } from '../pictures/when-still.mjs';

const patience = 15_000;
const forSteps = 5_000;
const forRest = 5_000;
const roles = ['button', 'link', 'tab', 'menuitem', 'switch', 'checkbox', 'radio', 'textbox'];
const madeByAnswers = /^Failed to load resource/;

async function press(page, name, button) {
  const options = { name, exact: true };
  const visible = (locator) => locator.filter({ visible: true }).first();
  const controls = visible(
    roles.map((role) => page.getByRole(role, options)).reduce((all, one) => all.or(one)),
  );
  const words = visible(page.getByText(name, { exact: true }));
  await controls.or(words).first().waitFor({ timeout: forSteps });
  await ((await controls.isVisible()) ? controls : words).click({ button, timeout: forSteps });
}

const isFieldChosen = () =>
  document.activeElement.isContentEditable ||
  ['INPUT', 'TEXTAREA'].includes(document.activeElement.tagName);

async function namesOfButtons(page) {
  const names = await page
    .getByRole('button')
    .filter({ visible: true })
    .evaluateAll((all) => all.map((one) => one.getAttribute('aria-label') ?? one.textContent));
  return [...new Set(names.map((name) => `"${name.trim().slice(0, 40)}"`))].join(', ');
}

async function walk(page, steps) {
  for (const { does, text } of steps) {
    if (does !== 'type') {
      const isPressed = await press(page, text, does === 'menu' ? 'right' : 'left').then(
        () => true,
        () => false,
      );
      if (isPressed) continue;
      return [`nothing here is called "${text}" and can be pressed: ${await namesOfButtons(page)}`];
    }
    if (!(await page.evaluate(isFieldChosen))) {
      return [`no field is chosen for "${text}". Press the field by its name first`];
    }
    await page.keyboard.type(text);
  }
  return [];
}

const chooseLanguage = (language) => {
  if (window === window.top) localStorage['tsynapse\\language'] ??= language;
};

const tooWide = () => document.documentElement.scrollWidth - document.documentElement.clientWidth;

export async function look(browser, origin, one, view, steps) {
  const { size, theme, rule, language, hasItsWords, mayFail } = view;
  const found = [];
  const { page, problems } = await openPage(browser, origin, one, {
    ...{ size, theme, rule },
    context: { deviceScaleFactor: 2, reducedMotion: 'reduce' },
    beforeOpening: async (opened) => {
      await opened.addInitScript(chooseLanguage, language);
      opened.on('console', (message) => {
        if (message.type() !== 'error' || madeByAnswers.test(message.text())) return;
        found.push(`the console says: ${message.text().split('\n')[0]}`);
      });
      opened.on('response', (response) => {
        const { pathname } = new URL(response.url());
        if (mayFail || response.status() < 400) return;
        found.push(`${response.request().method()} ${pathname} got ${response.status()}`);
      });
    },
  });
  page.setDefaultTimeout(patience);
  if (hasItsWords && one.shows) {
    await isShown(page, one).catch(() => found.push(`it does not show "${one.shows}"`));
  }
  found.push(...(await walk(page, steps)));
  const { picture } = await whenStill(page, forRest);
  const width = await page.evaluate(tooWide);
  if (width > 0) found.push(`the page is ${width} px wider than the window`);
  await page.close();
  return {
    picture,
    found: [...new Set([...problems.map((text) => `it broke: ${text}`), ...found])],
  };
}
