# Where a part of the app belongs

Read this before you add something that can be seen. The questions of the pull request template ask for it. The reasons are in [apps.md](../decisions/apps.md) of the decisions.

## The place

- **A thing has one page.** A second way there is a link, never a second page or a sheet with the same part. `all-pages.test.mjs` refuses a page that stands at an address and inside of another page.
- **A new feature first shapes a page that is there.** A page of its own needs a job that no page has.
- **A setting stands where its effect is seen.** The page Settings has no switch, it only leads on, and a setting that the app can decide by itself is not one. The same test refuses a setting of the hub that two pages change.
- **A page is at most two steps from the bar or from Settings.** The test follows the links in the code and names each page that is farther away, or that nothing leads to.
- **The bar at the bottom has at most eight places.** What shows one device opens from that device.
- **What the hub happens to know is no reason to show it.** Say which question of a person it answers.
- **A text is about the user:** what they have and what they can do. It never tells how far our own work is, such as unchecked, untested or "for now". This holds for the app, the hub, its messages, the desktop app and the widgets. [words.md](../words.md) has the word for each thing.

## The kind

The first line that fits is the answer.

| Kind | When |
| --- | --- |
| In the page | one control, or up to four choices, and the result shows at once |
| Menu | one action or one value from a list, without typing |
| Popover | a few words about what was pressed, or one or two controls for it, without typing |
| Question | only before something that cannot be taken back, that opens a door, or that leaves the app. Everything else happens at once and offers Undo |
| Sheet | one small task that belongs to what lies under it, with up to three fields |
| Form that fills the phone (`fillsPhone` of `BottomSheet`) | more than three fields, or a second step. In a wide window it is a dialog |
| Screen | it has an address, holds a list that grows, or something leads on from it |

**A question says why it asks.** `confirm` does not compile without `because`: `'lost'` makes its button red, `'access'` opens a door, `'outside'` leaves the app. When none fits, do it and offer Undo.

**One sheet at a time.** `openSheet` closes the sheet that is open, and lint refuses `SheetManager.show`. Three things may stand on top of a sheet:

- a menu and a question, because both are gone after one press,
- a picker of one value, such as a day, a time or a span. It returns to the field that opened it, and nothing leads further from there.

**Typed text does not go with a swipe.** A sheet asks before a swipe, Back or Escape takes it along. Its fields come from `@tsynapse/ui`, or say `useTypedText`.

**A list that grows is a page.** Lint refuses `QueryList`, `GroupedList`, `FeedList` and `fetchNextPage` in a file named `*-sheet.tsx`.

The table follows the guidelines of [Material 3](https://m3.material.io/components/bottom-sheets/guidelines) and [Apple](https://developer.apple.com/design/human-interface-guidelines/sheets).
