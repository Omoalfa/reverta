# Button

Buttons trigger one action, labelled with a verb in sentence case ("Submit proposal", "Approve milestone").

Classes: `rv-btn` plus one of `rv-btn-primary`, `rv-btn-ghost` or `rv-btn-danger` (none = secondary). Height 40 px, `radius-sm`; give mobile buttons a 44 px touch target.

- Use **one primary** per view, for the thing the page exists for.
- **Danger** is for withdrawing, rejecting or removing; confirm it in an in-page dialog first.
- Disabled buttons should have a visible reason nearby ("Escrow balance is lower than this milestone").
- Focus shows a 2 px `focus-ring` outline with a 2 px offset.
