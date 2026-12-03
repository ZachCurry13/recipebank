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

- Recipe page (0.10.0): the safety answer first, then **Start cooking**, **Add to list** and **⋯ More**; picking
  who's eating is folded; the rating moved to the bottom.

Next candidates: Admin, Add a recipe, the Library.
