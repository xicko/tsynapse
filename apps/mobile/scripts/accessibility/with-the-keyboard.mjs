import { busyComputer, settles } from '../all-pages/waits.mjs';

const mostStops = 1_500;
const moves = 200;
const drawsLater = 100;

function lookAtFocus() {
  const element = document.activeElement;
  if (!element || element === document.body) {
    const hasVanished = window.lastStop?.isConnected === false;
    window.lastStop = undefined;
    return hasVanished ? { hasVanished } : undefined;
  }
  const stops = (window.stopsOfTab ??= new Set());
  const isAgain = stops.has(element) && element.localName !== 'iframe';
  stops.add(element);
  const role = element.getAttribute('role') ?? element.localName;
  const said = element.getAttribute('aria-label') ?? element.textContent.trim().slice(0, 60);
  const { borderColor } = getComputedStyle(element);
  const { x, y, width, height } = element.getBoundingClientRect();
  const isOutlined = (part) => {
    const { outlineStyle, outlineWidth } = part ? getComputedStyle(part) : {};
    return outlineStyle !== undefined && outlineStyle !== 'none' && parseFloat(outlineWidth) > 0;
  };
  const hasOutline = isOutlined(element) || isOutlined(element.nextElementSibling);
  const hasCaret = element.matches('input, textarea, [contenteditable="true"]');
  const isColoredLine = role === 'separator' && !borderColor.startsWith('rgba(0, 0, 0, 0)');
  return {
    name: `${role} "${said}"`,
    isAgain,
    isMarked: hasOutline || hasCaret || isColoredLine,
    isInView: x + width > 0 && y + height > 0 && x < innerWidth && y < innerHeight,
  };
}

function missedByTab() {
  const pressed =
    'button, a[href], input, textarea, [role="button"], [role="link"], [role="switch"], [role="checkbox"], [role="slider"], [role="combobox"]';
  const movedByArrows =
    '[role="toolbar"], [role="tablist"], [role="radiogroup"], [role="listbox"], [role="menu"], [role="grid"], [role="tree"]';
  const nameOf = (element) =>
    element.getAttribute('aria-label') ?? element.textContent.trim().slice(0, 60);
  const isOff = (element) =>
    element.matches(':disabled, [aria-disabled="true"], [type="hidden"], [type="file"]') ||
    element.closest('[aria-hidden="true"], [inert]') !== null;
  const numbers = [...document.querySelectorAll('[role="spinbutton"]')].map(nameOf);
  const isKeyOfNumber = (name) =>
    numbers.some((number) => /^(Less|More): /.test(name) && name.endsWith(number));
  const reached = Object.groupBy([...(window.stopsOfTab ?? [])].map(nameOf), (name) => name);
  const shown = [...document.querySelectorAll(pressed)]
    .filter((element) =>
      element.checkVisibility({ visibilityProperty: true, opacityProperty: true }),
    )
    .filter((element) => !isOff(element) && !element.closest(movedByArrows))
    .filter((element) => !isKeyOfNumber(nameOf(element)));
  const shownAtFirst = shown.filter((element) => window.thereAtFirst.has(element));
  return Object.entries(Object.groupBy(shownAtFirst, nameOf))
    .filter(([name, all]) => all.length > (reached[name]?.length ?? 0))
    .map(([name]) => name);
}

function rememberWhatIsThere() {
  window.thereAtFirst = new WeakSet(document.querySelectorAll('*'));
  document.addEventListener('focusin', ({ target }) => {
    window.lastStop = target;
  });
}

async function isMarkedLater(page) {
  await settles(page, drawsLater);
  return (await page.evaluate(lookAtFocus))?.isMarked === true;
}

export async function pressTabThrough(page) {
  const found = new Set();
  let mayBeginAgain = false;
  await page.evaluate(rememberWhatIsThere);
  for (let pressed = 0; pressed < mostStops; pressed += 1) {
    await page.keyboard.press('Tab');
    const stop = await page.evaluate(lookAtFocus);
    if (!stop && pressed === 0) continue;
    if (!stop) break;
    if (stop.hasVanished) {
      mayBeginAgain = true;
      continue;
    }
    if (stop.isAgain) {
      if (!mayBeginAgain) found.add(`Tab does not go on after ${stop.name}`);
      break;
    }
    mayBeginAgain = false;
    if (!stop.isMarked && !(await isMarkedLater(page)))
      found.add(`Tab stops at ${stop.name} without a visible mark`);
    if (!stop.isInView) found.add(`Tab stops at ${stop.name}, which is out of view`);
    if (pressed === mostStops - 1) return [...found];
  }
  for (const name of await page.evaluate(missedByTab)) found.add(`Tab never reaches "${name}"`);
  return [...found];
}

async function arrowMoves(page, key, { label, from, to }) {
  await page.keyboard.press(key);
  const moved = page.waitForFunction(
    (wanted) => {
      const tab = document.activeElement;
      const isInRow = tab?.closest('[role="tablist"]')?.getAttribute('aria-label') === wanted.label;
      const name = tab?.textContent;
      return isInRow && name !== wanted.from && (wanted.to ?? name) === name;
    },
    { label, from, to },
    { timeout: busyComputer },
  );
  const hasMoved = await moved.then(
    () => true,
    () => false,
  );
  await settles(page, moves);
  return hasMoved;
}

export async function moveThroughTabs(page) {
  const found = [];
  const rows = await page.locator('[role="tablist"]').filter({ visible: true }).all();
  const innerFirst = rows.toReversed();
  for (const row of innerFirst) {
    if ((await row.locator('[role="tab"]').count()) < 2) continue;
    const label = await row.getAttribute('aria-label');
    const start = row.locator('[role="tab"][tabindex="0"]');
    if ((await start.count()) !== 1) {
      found.push(`Tab does not stop once at the row of tabs "${label}"`);
      continue;
    }
    const first = await start.textContent();
    await start.focus();
    const canMove =
      (await arrowMoves(page, 'ArrowRight', { label, from: first })) &&
      (await arrowMoves(page, 'ArrowLeft', { label, to: first }));
    if (!canMove) found.push(`The arrow keys do not move through the row of tabs "${label}"`);
  }
  return found;
}
