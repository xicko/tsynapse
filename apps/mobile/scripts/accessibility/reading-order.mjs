function findReadLate() {
  const slack = 2;
  const nameOf = (element) =>
    (element.getAttribute('aria-label') ?? element.textContent)
      .trim()
      .replace(/\s+/g, ' ')
      .slice(0, 60);
  const isRead = (element) =>
    element.checkVisibility({ visibilityProperty: true, opacityProperty: true }) &&
    !element.closest('[aria-hidden="true"], [inert], svg');
  const drawnIn = (element) =>
    [...element.children].flatMap((child) =>
      getComputedStyle(child).display === 'contents' ? drawnIn(child) : [child],
    );
  const hasWords = (element) =>
    element.hasAttribute('aria-label') ||
    element.matches('input, textarea') ||
    [...element.childNodes].some(({ nodeType, data }) => nodeType === 3 && data.trim());
  const around = (one, other) => ({
    left: Math.min(one.left, other.left),
    top: Math.min(one.top, other.top),
    right: Math.max(one.right, other.right),
    bottom: Math.max(one.bottom, other.bottom),
  });
  const inside = (place, frame) => ({
    left: Math.max(place.left, frame.left),
    top: Math.max(place.top, frame.top),
    right: Math.min(place.right, frame.right),
    bottom: Math.min(place.bottom, frame.bottom),
  });
  const isSeen = ({ left, top, right, bottom }) => right - left > 1 && bottom - top > 1;
  const found = [];
  const isBefore = (later, earlier) => {
    const shared = Math.min(later.bottom, earlier.bottom) - Math.max(later.top, earlier.top);
    const lower = Math.min(later.bottom - later.top, earlier.bottom - earlier.top);
    const isLeft = later.right <= earlier.left + slack && shared > lower / 2;
    const isAbove = later.bottom <= earlier.top + slack && later.left < earlier.right - slack;
    return isLeft || isAbove;
  };
  const compare = (parts) => {
    for (const [index, later] of parts.entries()) {
      for (const earlier of parts.slice(0, index)) {
        if (isBefore(later.place, earlier.place)) {
          found.push(
            `"${nameOf(later.element)}" stands before "${nameOf(earlier.element)}" and is read after it`,
          );
        }
      }
    }
  };
  const placeOf = (element) => {
    if (!isRead(element)) return undefined;
    const parts = drawnIn(element).flatMap((child) => {
      const place = placeOf(child);
      return place ? [{ element: child, place }] : [];
    });
    compare(parts);
    const own = element.getBoundingClientRect();
    const isOwn = hasWords(element) && isSeen(own);
    const places = [...(isOwn ? [own] : []), ...parts.map(({ place }) => place)];
    if (places.length === 0) return undefined;
    const whole = places.reduce(around);
    if (getComputedStyle(element).overflow === 'visible') return whole;
    const shown = inside(whole, own);
    return isSeen(shown) ? shown : undefined;
  };
  placeOf(document.body);
  return [...new Set(found)];
}

export const readTheOrder = (page) => page.evaluate(findReadLate);

function findMissingParts() {
  const isThere = (selector) =>
    [...document.querySelectorAll(selector)].some((element) => element.checkVisibility());
  return [
    ...(isThere('main, [role="main"]') ? [] : ['the page has no main part']),
    ...(isThere('h1, [role="heading"][aria-level="1"]') ? [] : ['the page has no title on it']),
  ];
}

export const readTheParts = (page) => page.evaluate(findMissingParts);
