export const highPhone = { width: 360, height: 2400 };

const growth = 2;
const code = '**/_expo/static/js/**/*.js';
const scaleOfTheBuild = /fontScale:1(?=[,}])/g;

function enlarge(times) {
  const done = new WeakSet();
  const isSize = (name, value) =>
    /^--f-(size|si|lineHeight|li)-/.test(name) ||
    (/^(font-size|line-height)$/.test(name) && /^[\d.]+px$/.test(value));
  const grow = (rules) => {
    for (const rule of rules) {
      if (rule.cssRules?.length) grow(rule.cssRules);
      if (!rule.style || done.has(rule)) continue;
      done.add(rule);
      for (const name of [...rule.style]) {
        const value = rule.style.getPropertyValue(name);
        if (!isSize(name, value)) continue;
        const priority = rule.style.getPropertyPriority(name);
        rule.style.setProperty(name, `${Number.parseFloat(value) * times}px`, priority);
      }
    }
  };
  const all = () => [...document.styleSheets].forEach((sheet) => grow(sheet.cssRules));
  document.addEventListener('DOMContentLoaded', () => {
    all();
    new MutationObserver(all).observe(document.head, { childList: true, subtree: true });
  });
  const insertRule = CSSStyleSheet.prototype.insertRule;
  CSSStyleSheet.prototype.insertRule = function insertLarge(...given) {
    const place = insertRule.apply(this, given);
    grow([this.cssRules[place]]);
    return place;
  };
}

async function sendLarge(route) {
  const response = await route.fetch();
  const text = await response.text();
  const body = text.replaceAll(scaleOfTheBuild, `fontScale:${growth}`);
  await route.fulfill({ response, body });
}

export async function withLongWordsInLargeLetters(page) {
  await page.route(code, (route) => sendLarge(route).catch(() => undefined));
  await page.addInitScript(enlarge, growth);
  await page.addInitScript(() => {
    localStorage['tsynapse\\language'] = 'mn';
  });
}

const hasWords = () => document.body.innerText.trim().length > 10;

export const showsWords = (page) => page.waitForFunction(hasWords);

function findButtonsWithoutRoom() {
  const isSeen = (element) =>
    element.getBoundingClientRect().width > 1 &&
    element.checkVisibility({ opacityProperty: true, visibilityProperty: true });
  const scrollsAside = (element) => {
    for (let up = element.parentElement; up; up = up.parentElement) {
      const { overflowX } = getComputedStyle(up);
      if (/auto|scroll/.test(overflowX) && up.scrollWidth > up.clientWidth + 1) return true;
    }
    return false;
  };
  const isSentence = ({ textContent }) =>
    /\p{Script=Cyrillic}/u.test(textContent) && !textContent.includes(' · ');
  const isCut = (element) => {
    const { overflowX, webkitLineClamp } = getComputedStyle(element);
    if (overflowX !== 'hidden') return false;
    const isTooHigh = webkitLineClamp !== 'none' && element.scrollHeight > element.clientHeight + 2;
    return element.scrollWidth > element.clientWidth + 1 || isTooHigh;
  };
  const wordsIn = (button) =>
    [...button.querySelectorAll('*')].filter((element) =>
      [...element.childNodes].some(({ nodeType, data }) => nodeType === 3 && data.trim()),
    );
  const least = 5;
  return [...document.querySelectorAll('button, [role="button"]')]
    .filter(isSeen)
    .flatMap((button) => {
      const name = (button.getAttribute('aria-label') ?? button.textContent).trim().slice(0, 80);
      const { left, right } = button.getBoundingClientRect();
      const beside = Math.round(Math.max(right - innerWidth, -left));
      const words = wordsIn(button);
      return [
        ...(beside >= least && !scrollsAside(button)
          ? [`"${name}" stands ${beside} px off the screen`]
          : []),
        ...(words.length === 1 && isSentence(words[0]) && isCut(words[0])
          ? [`"${name}" cuts its words`]
          : []),
      ];
    });
}

export const readButtonsWithoutRoom = (page) => page.evaluate(findButtonsWithoutRoom);
