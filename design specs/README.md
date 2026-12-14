# Reverta brand system

Reverta is a platform for lease-and-develop property deals: landowners list land, developers propose, and both sides run construction, escrow and the lease's rent in one place until the property is handed back. The name comes from *reversion*, the property returning to its owner when the lease ends.

**Tagline:** Build on it. Hand it back.

## Brand idea

Every deal on Reverta ends the same way: the property comes home. The mark draws that promise as an R whose leg curves back into a return arrow pointing at its own stem. The whole system should feel like a well-kept deal file: calm, exact, and trustworthy with other people's land and money.

## Voice

Plain, precise, steady. We write like a careful lawyer who also explains things well.

- **Lead with the fact and the number.** "₦4,200,000 released. 2 of 5 milestones approved." Not "Great progress on your project!"
- **Name the next step.** "No proposals yet. Verified listings show first in developer searches."
- **Sentence case everywhere**, including buttons: "Submit proposal", "Approve milestone".
- **No hype, no exclamation marks, no emoji** in product UI.
- **Say who acts.** "The landowner approves each milestone before escrow releases it."
- Money is always written with the naira sign and thousands separators: ₦12,500,000. Dates as 3 Dec 2026.

## Logo

The logo has two parts: the **mark** (the return-arrow R on a Canopy Green rounded tile) and the **wordmark** (lowercase "reverta" in Plus Jakarta Sans Bold, outlined). See the Logos assets for every file.

| Version | File | Use |
| --- | --- | --- |
| Primary horizontal | reverta-logo.svg | Default on bg and surface |
| Stacked | reverta-logo-stacked.svg | Square spaces, splash screens, signage |
| On green | reverta-logo-on-green.svg | On primary fills: white tile, green R, white wordmark |
| On dark | reverta-logo-on-dark.svg | Dark mode and dark photography |
| One colour | reverta-logo-mono-ink.svg | Fax, stamps, engraving, single-colour print |
| Mark | reverta-mark.svg | App icon, favicon, avatars, small spaces |
| Symbol | reverta-symbol.svg | The R alone, for watermarks and loaders |
| Wordmark | reverta-wordmark.svg | Only where the mark already appears nearby |

**Clear space:** keep space equal to half the mark's height on every side.
**Minimum size:** horizontal logo 120 px wide (25 mm in print); mark alone 20 px (favicon uses a slightly heavier stroke at 32 px).

**Don't:** recolour the tile outside primary, white or the dark-mode green; stretch, rotate or add effects; put the primary logo on a busy photo (use on-dark or on-green); rebuild the wordmark in live text; separate the arrow from the R.

## Colour

Green carries trust and land, Laterite (red earth) carries property and place, and **gold is reserved for money in escrow**, so people learn that gold always means funds.

- `bg` is the page; `surface` is anything raised. Cards use a `line` border, never a shadow.
- `primary` is the only action colour. One primary button per view.
- `escrow` appears only inside escrow components. It is never body text on light surfaces; put `ink` on `escrow-soft` instead.
- Status uses a `-soft` background with its matching text token (`success` on `success-soft`), and always a word, never colour alone.
- Every text token passes 4.5:1 on the grounds its usage note names, in both themes.

**Change from the PRD palette:** to pass 4.5:1 in light mode, `secondary` moved from #B8562E to #A84E29, `success` #1F8A4C to #1A7A43, `warning` #B7791F to #8F5C15, `danger` #C0392B to #B23226 and `info` #2563EB to #1F55D0. Dark-mode values are unchanged.

## Typography

- **Plus Jakarta Sans** (`--font-display`) for headings, 600 to 700 weight, slightly tight tracking.
- **Inter** (`--font-sans`) for everything else.
- **Figures:** every amount, count, date and table number uses tabular numerals (`font-variant-numeric: tabular-nums`, class `rv-figure`) so columns line up.
- Both fonts are included as variable woff2 files under the SIL Open Font License.

## Iconography

Use Lucide icons at 20 px (24 px on mobile nav), 1.5 px stroke, round caps and joins, matching the mark's rounded strokes. Icons take `ink-muted` by default and `primary` when active. Gold escrow icons are the only coloured exception.

## Imagery

Real Nigerian sites and buildings in daylight: plots before development, buildings in progress, finished homes with people living in them. Avoid stock handshakes, glossy renders presented as finished buildings, and anything that suggests a deal is guaranteed.

## Layout

Spacing follows `space-1` to `space-8` (4 to 64 px). Content width tops out at 1200 px. Cards use `radius-md` and `space-5` padding (`space-4` on mobile); buttons and inputs use `radius-sm`; badges use `radius-pill`. Touch targets are at least 44 px.

## Components

The components are CSS classes in `components/bundle.css` (prefix `rv-`), built only from these tokens: Button, Badge, StatCard, EscrowCard and MilestoneTimeline. Each has a guideline and a live preview. They are a reference for the MVP's React components, for example as a shadcn/ui theme.

## Applications

The Applications assets show the system at work: a link-share image, a social avatar and a business card (front and back, with placeholder details).
