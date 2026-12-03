# Themes

Everything that decides how RecipeBank looks, as opposed to how pages are laid out, lives in this folder:

- `dark.css`: the dark theme (the default).
- `light.css`: the light theme (on when someone picks Light, or their device is in light mode).
- `warm.css`: Warm, a light "kitchen card" look. It builds on `light.css` and changes only the grays, the main
  button and the heading font.

To change a color, edit the numbers in one of these files. Colors are written as `R G B` (0 to 255) so the rest of
the app can make see-through versions of them; `250 246 240` is `#faf6f0`. These files are plain CSS served as they
are, so a change needs no CSS build; it ships with the next release like any other file.

Pages never name raw colors. They use the names below, through Tailwind classes such as `bg-slate-900`.

| Name | What it colors |
| --- | --- |
| `--slate-950` | the page |
| `--slate-900` | cards, the bottom bar, pop-up windows |
| `--slate-800` | raised things (secondary buttons, fields, chips) |
| `--slate-700` | thin lines and borders |
| `--slate-400` | secondary text (labels, notes) |
| `--slate-100` | main text |
| `--emerald-*` | "safe" and "OK" (green); also the selected filter chip |
| `--rose-*` | "not safe" and allergy warnings (red); keep it red in every theme |
| `--amber-*` | "not sure" and "check the label" (yellow) |
| `--sky-*`, `--indigo-*`, `--teal-*`, `--violet-*`, `--orange-*` | small category colors (course, cuisine) |
| `--rb-button`, `--rb-on-button` | the main button on each screen, and its text |
| `--rb-font-head` | the heading font (`inherit` uses the body font) |
| `--rb-meta` | the phone's status bar color (a `#` color) |

A new theme: copy `warm.css`, change the class in the first line, add the file to the `<link>` lines in
`index.html` (and `guest.html`, `tv.html`, `share.tmpl.html`), and add it to the theme choices in
`web/static/js/profile.js`, `appearance.js` and `handlePrefs` in `internal/api/auth_handlers.go`.
