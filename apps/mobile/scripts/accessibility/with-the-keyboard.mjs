const mostStops = 1_500;
const moves = 200;

function lookAtFocus() {
  const element = document.activeElement;
  if (!element || element === document.body) return undefined;
  const stops = (window.stopsOfTab ??= new Set());
  const isAgain = stops.has(element);
  stops.add(element);
  const role = element.getAttribute('role') ?? element.localName;
  const said = element.getAttribute('aria-label') ?? element.textContent.trim().slice(0, 60);
  const { outlineStyle, outlineWidth, borderColor } = getComputedStyle(element);
  const { x, y, width, height } = element.getBoundingClientRect();
  const hasOutline = outlineStyle !== 'none' && parseFloat(outlineWidth) > 0;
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
    'button, a[href], input, textarea, [role="button"], [role="link"], [role="switch"]';
  const movedByArrows =
    '[role="toolbar"], [role="tablist"], [role="radiogroup"], [role="listbox"], [role="menu"], [role="grid"], [role="tree"]';
  const isOff = (element) =>
    element.matches(':disabled, [aria-disabled="true"], [type="hidden"], [type="file"]') ||
    element.closest('[aria-hidden="true"], [inert]') !== null;
  return [...document.querySelectorAll(pressed)]
    .filter((element) =>
      element.checkVisibility({ visibilityProperty: true, opacityProperty: true }),
    )
    .filter((element) => !isOff(element) && !element.closest(movedByArrows))
    .filter((element) => !window.stopsOfTab?.has(element))
    .map(
      (element) => element.getAttribute('aria-label') ?? element.textContent.trim().slice(0, 60),
    );
}

export async function pressTabThrough(page) {
  const found = new Set();
  for (let pressed = 0; pressed < mostStops; pressed += 1) {
    await page.keyboard.press('Tab');
    const stop = await page.evaluate(lookAtFocus);
    if (!stop && pressed === 0) continue;
    if (!stop) break;
    if (stop.isAgain) {
      found.add(`Tab does not go on after ${stop.name}`);
      break;
    }
    if (!stop.isMarked) found.add(`Tab stops at ${stop.name} without a visible mark`);
    if (!stop.isInView) found.add(`Tab stops at ${stop.name}, which is out of view`);
    if (pressed === mostStops - 1) return [...found];
  }
  for (const name of await page.evaluate(missedByTab)) found.add(`Tab never reaches "${name}"`);
  return [...found];
}

export async function moveThroughTabs(page) {
  const found = [];
  const rows = await page.locator('[role="tablist"]').filter({ visible: true }).all();
  for (const row of rows) {
    if ((await row.locator('[role="tab"]').count()) < 2) continue;
    const name = await row.getAttribute('aria-label');
    const start = row.locator('[role="tab"][tabindex="0"]');
    if ((await start.count()) !== 1) {
      found.push(`Tab does not stop once at the row of tabs "${name}"`);
      continue;
    }
    await start.focus();
    const before = await row.locator('[role="tab"]:focus').textContent();
    await page.keyboard.press('ArrowRight');
    await page.waitForTimeout(moves);
    const after = row.locator('[role="tab"]:focus');
    if ((await after.count()) === 0 || (await after.textContent()) === before)
      found.push(`The arrow keys do not move through the row of tabs "${name}"`);
    await page.keyboard.press('ArrowLeft');
    await page.waitForTimeout(moves);
  }
  return found;
}
