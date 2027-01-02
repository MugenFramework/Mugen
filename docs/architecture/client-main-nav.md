# Client menubar (v0.3.1)

Navigation stays on the **classic Mugen menu bar** (`Mugen`, `View`, `Attack`, `Scripts`, `Theme`, `Help`). There is no extra sidebar or in-session top nav bar.

## Icons

Menu entries use a shared icon set under `client/data/icons/menu/` (editable **SVG** sources, **PNG** baked at 22px for Qt via `rsvg-convert`, bundled in `Mugen.qrc`). Icons are applied in `MugenUi::setupUi` through `ApplyMenuIcon` (`include/UserInterface/MenuIcons.hpp`).

Top-level menus and their usual actions (Listeners, Session table/graph, Ops, Event Viewer, Payload, Scripts, etc.) each have a matching glyph. The **Mugen** menu uses the brand asset `:/images/MugenLogo` at runtime (`MugenMenuLogoPixmap` in `MenuIcons.hpp`): dark line art is converted to **white** strokes with soft alpha (no destructive threshold). Other menu glyphs use baked PNGs from `data/icons/menu/`.

## Ops panel

The **Ops** bottom tab and its internal text tabs are unchanged in behaviour; only the main application chrome is iconized.