# Shared components

What every shared component keeps to, and where it lives. The tokens are in `packages/ui/src/theme`. **Settings > About > Components** in the app shows all of them, by category and with a search.

## Where a component lives

| Place | What | Imported as |
| --- | --- | --- |
| `packages/ui/src/components`, `menu`, `toast`, `hint` | what nearly every page uses | `@tsynapse/ui` |
| `packages/ui/src/<family>/<component>.tsx` | a component of a family: `choices`, `fields`, `dates`, `popover`, `show`, `content` | `@tsynapse/ui/choices/switch` |
| `apps/mobile/src/components` | what needs the app, such as the hub or an address, and nothing of a feature | `@/components/…` |

`@tsynapse/ui` is one file that every start loads. A component of a family has a separate address, so one that a single page uses is loaded with this page. That is why nothing in the first row may import from a family. When a part differs in a browser, the `.web.tsx` file stands behind the component, because an address of a package does not look for one.

**The frame of the app is loaded at the start,** with everything that it imports: the sidebar, the tabs and what listens on every page. Shared code comes with the first page that needs it. What the first page does not show goes behind `import()`: a sheet through `lateSheet` in `src/sheets/app-sheets.web.tsx`, and a part with a separate library through `whenLoaded`, as `Calendar`, `LineChart` and `DataTable` do it. All parts that need this library go through the same file. The build stops when the start gets too large.

`pnpm --filter @tsynapse/mobile build` ends with the size of what the start loads. A pull request with a new component says this number before and after.

Parts that only one family uses are in its folder `parts`. They need no example of their own.

## What every component does

- **It builds on a library** or on a part of Tamagui. Only the look is ours.
- **It has every state:** disabled, busy, error, focus, pressed, and empty where that can happen. A state that cannot happen has its reason in the gallery.
- **It keeps the focus.** A button that goes off because of its own press, such as the arrow at the last page, takes `keepsFocus`. A busy button does it automatically. Otherwise a browser starts again at the top of the page.
- **It can be used without seeing it:** a name, a role and a value for TalkBack and VoiceOver, and the keys that the [ARIA patterns](https://www.w3.org/WAI/ARIA/apg/patterns/) name for a browser. What appears automatically stands in `Spoken`, otherwise a phone does not say it.
- **It says what is wrong in `FieldNote`,** also when a sentence stands in place of the field because there is nothing to choose. The button of a form in a sheet, `FormButtons`, leads to the topmost one.
- **It can be hit:** the target is 48 dp, also when the drawing is smaller.
- **It holds what is put in:** text at 200 %, long names, and a page from right to left. `useDirection` says the direction. Use the names with `Inline`, such as `marginInlineStart` and `insetInlineEnd`, instead of left and right. The short forms `marginStart` and `start` do nothing in a browser, and a line with such a name needs `borderStyle: 'solid'` beside it. The linter finds the short forms and says what they need. It does not look for a missing `borderStyle`.
- **Letters that are typed have 16 px at least** (`typedLook`). Safari on an iPhone zooms into a field with smaller ones. How high a field may grow is said in lines (`mostLines`), so as many fit with large letters.
- **It takes its values from the tokens,** and works in the light and the dark theme. The ring of the focus, what is faded and the curve have names beside them: `focusRing`, `faded` and `settleCurve`. Code and paths take `codeStyle`. The linter also finds a number in a sum and one that another file passes. A page that runs in a web view, such as the terminal, takes them from `@tsynapse/ui/plain`, which brings no component along.

## Looks

- **Buttons, tabs and choices have small corners,** `$4` as our buttons, and never the shape of a pill. The track of a switch, a round mark and a badge may be round.
- **A button shows its shape:** a fill, or the look `outline`. The look `ghost` is only for rows that open or fold something, titles in a header, and buttons that are only a picture. Those are an `IconButton` with a name for screen readers, which shows as a hint on a computer.
- **The end of a row goes below its text** when both have no room beside each other. `Row` does it, and `endGoesBelow` with `textBeforeAnEnd` do it for a line of your own. That text must not get a `flexShrink`: phones count the only part that both grows and shrinks as 0 wide, so the line would never wrap there, but would in a browser. Lines of your own below the title, such as those of a device, are the children of `Row`.
- **Large letters get room, not smaller words.** With letters above 120 % a `Button` grows with its words and a `Text` of two or more lines gets more of them. A detail that has one line takes `oneLineOrTwo()`. The titles of pages stay as large as the native ones, which do not grow.
- **A row and a button of a sheet have a picture on the left where there is room.** `pictures` in `packages/ui/src/theme` is the one list of what stands for what, such as a backup or "Later", and `icon` takes a name from it. `Group` and `SheetButtons` measure: when a title or a word breaks only because of the pictures, all of them go, so everything beside each other begins at one place. `InfoRow` is a row that only says something, and `BelowRow` puts more below a row, in line with its title. The types ask each row and each fact for its `icon`. When there is a reason for none, `withoutPicture('…')` holds it. A rule of the linter finds the same picture twice in one group and a picture that has no name in the list. A button over the whole width is a `WideButton`, whose words may take a second line.
- **Height and width move smoothly, together with a fade,** with the times and the curve of `theme/motion.ts`. Nothing moves like a spring and nothing jumps. `Reveal`, `SmoothHeight`, `Swap` and `FadeIn` do this already. Inside a row that wraps or a centered column each of them stands in a `View` with `maxW="100%"`. A browser makes them as wide as everything in them in one line otherwise, and a phone does not show it.
- **Movement runs outside of JavaScript,** with Reanimated or the `animation` of Tamagui, and rests when the system asks for less movement.
- **What only movement would tell also has a word or a number.** A phone that saves its battery stops every ring and bar. A wait that can be longer than a second says "Sending…", its percent, or for how long.

## The gallery

**Settings > About > Components** has a page for each category, named by what one looks for. A component stands in one of them, and only the category that is open is loaded.

A new component takes two steps, both in `apps/mobile/src/features/gallery`:

1. **A line in `catalog.ts`,** in the category where one would look for it, with its name and with `words`: what others call it, such as "dropdown" or "modal". The search goes by them.
2. **An example of the same name** in the file of this category in `examples`, with one for each state. The types ask for it.

The tests of the gallery fail when a component is missing, when one cannot be drawn with little, much or broken data or from right to left, and when `axe-core` finds a shared one without a name, a role or a value. An example belongs to one category only, so that each category loads only its own.
