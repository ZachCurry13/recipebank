# Design guide

How RecipeBank pages are laid out. Colors and fonts are not here: they live in `web/static/themes/` (see its README).

Drawn from public guides: GOV.UK's "one thing per page" and Details pattern, Material Design's color roles (colors
named by job), and Apple's Human Interface Guidelines on hierarchy and space.

## Rules for every page

1. **One job per screen.** Each page answers one question ("can we all eat this?", "what's for dinner?"). Anything
   else sits behind a tap.
2. **One main button.** One `btn-primary` per screen, for the main action. Other actions are `btn-secondary`, or go
   under a **⋯ More** menu (a `<details>` dropdown) when there are more than two.
3. **Fold what is rarely used.** Settings, explanations and long lists start folded (`<details>`). The answer comes
   first; how to change it comes second.
4. **Short words.** Headings and buttons are 1 to 4 words. Help text is one short sentence under a field; longer
   explanations go in the guide.
5. **Same building blocks.** `card`, `chip-*`, `box-*`, `pick`, `btn-*` and sheets from `tailwind.input.css`. No
   one-off styles on a page.
6. **Phones first.** Check at 360×760 with long names: `scrollWidth` must be 360, and tap targets at least 40 px tall.
7. **Warnings only where they matter.** Allergy and safety warnings stay red and never fold away. Tips, counts and
   "not sure" notes are quiet.
8. **Colors by job.** Pages use the theme names (`slate-950` page, `slate-900` card, `rose` not safe, `emerald` safe,
   `amber` check, `btn-primary` main button), never raw color values.

## Pages done

- Recipe page: the safety answer first, then **Start cooking**, **Add to list** and **⋯ More**; picking who's eating
  is folded; the rating moved to the bottom.
- Admin and Me: one folded section per topic (`js/sections.js`), opened one at a time, the last one remembered.
- Plan: one main button, week arrows, and one row of "+ Dinner" buttons per day in place of an empty row per meal.
- Add: compact two-column choices on phones, so the form starts on the first screen.
- Edit: the optional details (makes, course, cuisine, heat) are folded.
- What's new: the newest three versions in full, older ones folded.
- Library, Tonight, Pantry, a collection, Cookbooks: at most one main button showing.

Not changed on purpose: the allergy lines on each ingredient ("I checked the label") stay visible (rule 7).
Not yet looked at closely: events, the cookbook printer, the guest and TV pages, the sign-in pages.
