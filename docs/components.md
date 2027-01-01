# Shared components

The rules for every shared component, and where it is. The tokens are in `packages/ui/src/theme`. The [gallery](#the-gallery) in the app shows all of them.

## Where a component is

| Place | What | Imported as |
| --- | --- | --- |
| `packages/ui/src/components`, `menu`, `toast`, `hint` | components that nearly every page uses | `@tsynapse/ui` |
| `packages/ui/src/<family>/<component>.tsx` | a component of a family: `choices`, `fields`, `dates`, `popover`, `show`, `content` | `@tsynapse/ui/choices/switch` |
| `apps/mobile/src/components` | components that need the app, such as the hub or a route, but no feature | `@/components/…` |

`@tsynapse/ui` is one entry point that is always loaded at startup. A component of a family has its own entry point, so one that only a single page uses is loaded with this page. That is why nothing in the first row may import from a family. When a part differs in a browser, the component imports a file with a `.web.tsx` variant, because the `exports` of a package do not resolve `.web.tsx`.

**The frame of the app is loaded at startup,** with everything that it imports: the sidebar, the tabs and everything that listens on every page. Shared code is loaded with the first page that needs it. Load what the first page does not show with `import()`: a sheet through `lateSheet` in `src/sheets/app-sheets.web.tsx`, and a part that brings its own library through `whenLoaded`, as `Calendar`, `LineChart` and `DataTable` do. All parts that need this library import it through the same file. The build fails when the startup bundle gets too large.

`pnpm --filter @tsynapse/mobile build` prints the size of the startup bundle at the end. A pull request with a new component states this number before and after.

Parts that only one family uses are in its folder `parts`. They need no example of their own.

## What every component does

- **It builds on a library** or on a part of Tamagui. Only the styling belongs to tsynapse.
- **It has every state:** disabled, busy, error, focus, pressed, and empty where that can happen. A state that cannot happen has its reason in the gallery.
- **It keeps the focus.** A button that is disabled by its own press, such as the arrow at the last page, takes `keepsFocus`. A busy button does it automatically. Otherwise a browser starts again at the top of the page.
- **It can be used without seeing it:** a name, a role and a value for TalkBack and VoiceOver, and in a browser the keys of the [ARIA patterns](https://www.w3.org/WAI/ARIA/apg/patterns/). Text that appears automatically belongs into `Spoken`, otherwise a phone does not read it out.
- **It shows errors in `FieldNote`,** also when a sentence replaces the field because there is nothing to choose. The submit button of a form in a sheet, `FormButtons`, scrolls to the topmost error.
- **It is large enough to tap:** the touch target is 48 dp on a phone, also when the component looks smaller.
- **It works with any content:** text at 200 %, long names, and right-to-left layout. `useDirection` returns the direction. Use the names with `Inline`, such as `marginInlineStart` and `insetInlineEnd`, instead of left and right. The short forms `marginStart` and `start` do nothing in a browser, and a border with such a name also needs `borderStyle: 'solid'`. The linter finds the short forms and says what they need. It does not check for a missing `borderStyle`.
- **Text in a field has at least 16 px** (`typedLook`). Safari on an iPhone zooms into a field with smaller text. The maximum height of a field is given in lines (`mostLines`), so the same number of lines fits with large text.
- **It takes its values from the tokens,** and works in the light and the dark theme. The focus ring, the opacity of faded content and the easing curve have names, too: `focusRing`, `faded` and `settleCurve`. Code and paths take `codeStyle`. The linter also finds a number in a calculation and one that is imported from another file. A page that runs in a web view, such as the terminal, imports them from `@tsynapse/ui/plain`, which contains no components.

## Looks

- **Buttons, tabs and choices have small corners,** `$4`, and are never pill-shaped. The track of a switch, a round mark, a badge and the floating button with a name may be round.
- **The look of a button says how much it matters.** A page or a card has at most one filled button (`primary`), for its main action. Its most useful action has at least the look `outline`, also when nothing is filled. Side actions, such as Copy, Mute, Read again and "Show more", are a `QuietButton`. When every action is a side action, all of them may be quiet. On a card, Cancel beside a filled button has an outline. The linter finds two filled buttons beside each other. Whether the most useful action is quiet is a question for the review, because no tool knows which one that is.
- **The same action looks the same on every page.** What deletes is a `DeleteButton`: a bin, red words and an outline, apart from the others, at the other end of the row or on a line of its own. It is never filled and never quiet, and the linter finds a bin on another button with words. What ends something that runs is a `StopButton`. The answers to a question are an `AnswerButton`: the main one, such as Allow, is `primary`, one that reaches further, such as "Always…", is `soft`, a no such as Deny is `outline`, and one that answers later or in another way, such as "Change it…", is `plain`. The variant `ghost` is only for rows that open or collapse something, titles in a header, and buttons with only an icon. Those are an `IconButton` with a name for screen readers, which appears as a tooltip on a computer.
- **A `QuietButton` is always an icon with one or two words.** The words have the color and the weight of every other button, because gray words read like information or like something that is turned off. Only the icon is gray. While it is touched or has the focus it shows its area, and nothing moves. With a mouse it is 30 px high, for fingers 40 px, and invisible room around it makes that 44 and 48. So two rows of them are at least 14 px apart with a mouse and 8 px for fingers. `aria-label` says it in full, and text that belongs to it takes its sizes from `useQuietSizes`. Several are a `QuietActions`, which never wraps: what does not fit goes into a "…" menu, together with every action that is `inMenu`. `QuietCopy` changes to "Copied" in its place, so it needs no toast.
- **The end of a row wraps below its text** when both do not fit next to each other. `Row` does this, and `endGoesBelow` with `textBeforeAnEnd` do it for a custom row. That text must not get a `flexShrink`: on phones, the only element that both grows and shrinks counts as 0 wide, so the row would never wrap there, but would in a browser. Custom lines below the title, such as those of a device, are the children of `Row`.
- **Large text gets more space and is never made smaller.** With a text size above 120 % a `Button` grows with its label, and a `Text` with a limit of two or more lines gets more lines. A detail with one line takes `oneLineOrTwo()`. The titles of pages stay as large as the native ones, which do not grow.
- **A row and a button of a sheet have an icon on the left if there is enough space.** `pictures` in `packages/ui/src/theme` is the single list of icons and their meaning, such as a backup or "Later", and `icon` takes a name from it. `Group` and `SheetButtons` measure their content: when a title or a word wraps only because of the icons, all icons are hidden, so that all titles stay aligned. `InfoRow` is a row that only shows information, and `BelowRow` puts more content below a row, aligned with its title. The types require an `icon` for each row and each fact. When there is a reason for none, state it with `withoutPicture('…')`. A linter rule finds the same icon twice in one group and an icon that is not in the list. A button over the whole width is a `WideButton`, whose label may take a second line.
- **Height and width are animated together with a fade,** with the durations and the curve of `theme/motion.ts`. There are no spring animations and no jumps. `Reveal`, `SmoothHeight`, `Swap` and `FadeIn` do this already. Inside a row that wraps or a centered column, put each of them into a `View` with `maxW="100%"`. Otherwise a browser makes them as wide as their whole content on one line, which you do not see on a phone.
- **Animations run outside of the JavaScript thread,** with Reanimated or the `animation` of Tamagui, and stop when the system asks for reduced motion.
- **An animation is never the only indicator.** A phone in battery saver mode stops every spinner and progress bar. A wait that can be longer than a second shows "Sending…", the percentage, or the elapsed time.

## The gallery

**Settings > About > Components** has a page for each category, named after what a developer looks for. A component is in exactly one of them, and only the open category is loaded.

A new component takes two steps, both in `apps/mobile/src/features/gallery`:

1. **A line in `catalog.ts`,** in the category where a developer would look for it, with its name and with `words`: other common names, such as "dropdown" or "modal". The search uses them.
2. **An example of the same name** in the file of this category in `examples`, with one for each state. The types require it.

The tests of the gallery fail when a component is missing, when one does not render with little, much or invalid data or from right to left, and when `axe-core` finds a shared one without a name, a role or a value. An example belongs to one category only, so that each category loads only its own.
