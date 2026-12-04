# Visual design

An agent that builds a page checks that it renders and that axe is quiet. It rarely checks whether the page is well made: whether text collides at 860 px, whether a button label breaks in two on a phone, whether the page uses sixteen type sizes where six would do. Visual quality matters for acceptance because people judge a product by it in the first second, and because a badly made page is also harder to use (research note 09, section H).

The rules of this principle come in three classes, and the class decides what a rule may do.

- A **defect** is wrong in every style: overlapping text, clipped content, a page that scrolls sideways. A defect fails the check. One finding can be accepted through the `ignore` list of `agent-proof-web.yaml`, with a reason that a reviewer sees.
- A **convention** is a default that good designers break on purpose: a spacing scale, a type scale, a measure of 45 to 75 characters, one accent colour. A convention is reported as a signal with numbers and a screenshot, and it never fails the run. A deliberate break is declared once in the style spec, and declared items are listed separately.
- A **judgement** is about the result as a whole and cannot be measured. The art director compares the page with recognised products and gives advice, never a verdict that blocks.

The owner's sites appear below only as test subjects, where a check found something on them. Every "Good" example comes from a named design source or a recognised product.

## The style spec

The `style` block of `agent-proof-web.yaml` is the project's visual contract. It holds the scales the conventions measure against and the list of deliberate deviations. Every key is optional; without the block the checks use the defaults named in each rule and report that no style spec exists (V-21).

```yaml
style:
  tokens: design/tokens.json              # W3C design tokens; its colour tokens join style.colors
  spacing: {scale: [0, 4, 8, 12, 16, 24, 32, 48, 64, 96]}
  type: {scale: [14, 16, 18, 20, 24, 30, 36, 48], maxSizes: 8, maxWeights: 3, maxFamilies: 2}
  measure: {min: 45, max: 75, hardMax: 90}
  grid: {columns: 12, maxWidth: 1200, gutter: 24, margin: 16}
  colors: ["#1a1a1a", "#ffffff", "#0b57d0"]
  accent: "#0b57d0"
  maxColors: 16
  proportions: ["16:9", "3:2", "1:1"]
  deviations:
    - selector: .hero h1
      rule: V-10
      reason: The headline hangs into the left margin on purpose, in the Swiss manner.
```

A deviation names a selector, the convention it breaks and the reason. Elements inside the selector are left out of that convention's measurement and listed under `declared` in `web-result.json`. A deviation against a defect rule makes the configuration invalid.

## Layout defects

These rules run at every width of a sweep from 320 to 1440 px in steps of 40 (`checks.sweep`), or at the narrowest and the widest configured viewport, and they fail the check. Measurements count the line boxes of text nodes, not element boxes: a wrapped inline link has one box that spans two lines, and the field probe showed that element boxes report overlaps that are not there.

### V-01 Text does not overlap text or controls

Bad: on a card the price badge is positioned over the title, so "Managed Kubernetes cluster" and "From 49 EUR" share pixels. Good: blocks laid out by flex or grid flow, as in every component of IBM Carbon; text placed over a picture sits on a scrim inside an element marked `data-overlay`.

Enforced by: `runners/web`, test `V-01 overlap <route> [sweep-320-1440]`.

### V-02 Content is not clipped

Bad: a table cell with `overflow: hidden` cuts "Kubernetes 1.33" to "Kubernetes 1.3"; a description ends in an ellipsis and the full text is nowhere. Good: containers grow with their content, and where truncation is needed the element is marked `data-truncate` and carries the full text in `title` or `aria-label`.

Enforced by: `runners/web`, test `V-02 clipped`. Text wholly outside a clipping box, such as the next slide of a carousel, counts as hidden on purpose; only text that crosses the edge is reported.

### V-03 Nothing covers interactive elements or anchor targets

Bad: a cookie bar covers the "Submit" button at the end of the page; a sticky header hides the heading that a table-of-contents link jumps to. Good: `scroll-padding-top` equal to the header height; overlays that reserve space or can be dismissed.

Enforced by: `runners/web`, test `V-03 covered`. Each control is scrolled to the centre of the screen and must be the element at its centre point; each in-page link target is scrolled to the top and must start below every fixed or sticky bar.

### V-04 The layout holds at every width from 320 to 1440 px

Bad: a page passes at 360 and 1280 px, but its three-column row overflows between 720 and 880 px. Good: intrinsic layouts such as `grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr))`, and breakpoints chosen where the content breaks (Carbon 2x Grid, CSS container queries).

Enforced by: `runners/web`, test `V-04 overflow`, which names the widths at which the page scrolls sideways and the widest elements. U-09 still checks the named phone widths and takes the review screenshots.

### V-05 Buttons and short labels do not wrap

Bad: "Book a call →" and "Explore platform →" break onto two lines at 320 and 360 px (aenix.io in the field probe). Good: the button group of the GOV.UK Design System, which wraps whole buttons and stacks them full width on phones.

Enforced by: `runners/web`, test `V-05 wraps`: a button, tab, chip, badge or label of up to 40 characters whose text has more than one line box. An icon on its own line does not count. Mark a label that may wrap with `data-multiline`.

### V-06 The layout does not shift while loading

Bad: a banner inserted after the first paint pushes the hero 600 px down. Good: `width` and `height` on every image and embed, as web.dev recommends, and space reserved for late content.

Enforced by: `runners/web`, test `V-06 shift`: cumulative layout shift below 0.1 (the web.dev threshold). Images and embeds without dimensions or `aspect-ratio` are listed as signals.

### V-07 Images keep their proportions and their sharpness

Bad: a 2:1 picture stretched into a square box. Good: `object-fit: cover` with a chosen `object-position`, and `srcset` or Hugo image processing so the file has about as many pixels as the screen shows.

Enforced by: `runners/web`, test `V-07 images` at a device pixel ratio of 2. A stretched image fails; one with fewer than 0.9 or more than 2.5 times the device pixels it needs is a signal.

## Grid, spacing and alignment

### V-08 Spacing values come from one scale

Bad: 36 distinct margin, padding and gap values on one page, 32% of them on a 4 px grid (damn.academy in the field probe). Good: Carbon's spacing tokens (2 to 160 px), Material's 4 and 8 dp steps, or GOV.UK's 5-based scale. Which scale matters less than having one.

Enforced by: `runners/web`, test `V-08 spacing`: a signal when fewer than 90% of the values lie on `style.spacing.scale`, or by default on 1, 2 and multiples of 4 up to 96 and of 8 above. Equal side margins that centre a block are not counted. Stylelint (V-23) stops new raw values.

### V-09 Siblings of one kind have equal gaps

Bad: in a row of four cards the gaps are 16, 26 and 16 px because one card has its own margin. Good: the container owns the spacing with `gap` or a stack rule (`> * + *`), as Refactoring UI advises.

Enforced by: `runners/web`, test `V-09 gaps`: three or more siblings with the same tag and first class whose gaps differ by more than 2 px, and flex or grid containers with `gap` whose children add margins.

### V-10 Edges snap to a few columns, without near-misses

Bad: the hero text starts at x=167 and the next section at x=165 (aenix.io in the field probe). Good: one content container and a column grid, as in Carbon's 2x Grid, so every section starts on the same edges. A deliberate hang is declared.

Enforced by: `runners/web`, test `V-10 edges`: left edges in the first three screens. Two edges 1 to 3 px apart, each shared by two or more blocks, are reported first as a likely defect. More than 8 clusters of edges (or more than `grid.columns + 1`) and edges off the declared grid are signals.

### V-14 More space between groups than within them

Bad: a heading has 27 px above and 27 px below, so it belongs to neither block. Good: clearly more space before a heading than after it, and sections further apart than their parts, as the gestalt principle of proximity (NN/g) and Refactoring UI describe.

Enforced by: `runners/web`, test `V-14 structure`: headings with less than 1.5 times more space above than below, and adjacent sections closer to each other than the largest gap inside one of them.

## Typography

### V-11 Few type sizes, weights and families, from a scale

Bad: 16 sizes on one page, among them 13, 14 and 15 px (aenix.io); six weights of one family (cozystack.io). Good: GOV.UK uses eight sizes across its whole design system; a modular scale (Tim Brown, "More meaningful typography") or Utopia's fluid scale gives steps that read as distinct.

Enforced by: `runners/web`, test `V-11 type`: more than 8 sizes, two sizes less than 1.1 apart, sizes off `style.type.scale`, more than 3 weights or more than 2 families besides monospace. Fluid sizes are measured at the tested widths, so a fluid scale is declared through its sizes at those widths or as a deviation.

### V-12 Body text has a readable measure and leading

Bad: a paragraph at about 113 characters per line (aenix.io). Good: GOV.UK sets body text in a two-thirds column; Bringhurst gives 45 to 75 characters and Butterick up to 90 for the web; `max-width: 65ch` on prose.

Enforced by: `runners/web`, test `V-12 measure`: characters per line of paragraphs and list items of 100 or more characters, counted from their line boxes. Above 75 is a signal, above 90 a likely defect. Line height outside 1.3 to 1.7 for body text and 1.0 to 1.3 for wrapped headings is a signal.

### V-13 Headings are consistent and wrap cleanly

Bad: two `h2` on one page, one at 32 px and weight 500, the other at 40 px and weight 800 (cozystack.io); "talk?" alone on the last line of "Ready to talk?" at 320 px (aenix.io). Good: one style per heading level, and `text-wrap: balance` on headings (CSS Text Level 4).

Enforced by: `runners/web`, test `V-13 headings` for the styles and test `V-13 orphans` for one-word last lines of `h1` to `h3` at every sweep width.

## Hierarchy and colour

### V-15 Colours resolve to a small declared palette

Bad: 31 distinct text colours on one page, many of them a few units apart (damn.academy). Good: Material 3 colour roles, Carbon colour tokens, or Linear's theme generated from three variables in a perceptual colour space.

Enforced by: `runners/web`, test `V-15 colors`: computed text, background, border, fill and stroke colours converted to OKLab. Near-duplicates within ΔE 0.02, colours off `style.colors` and the tokens file, and more than `style.maxColors` distinct colours are signals.

### V-16 One accent, used for actions

Bad: the accent fills a promotional banner, so the button in the same colour no longer stands out. Good: GOV.UK's green start button and Material's primary role, used for the main action, links and the current state.

Enforced by: `runners/web`, test `V-16 accent`. The accent is `style.accent`, or the most frequent strongly coloured background of buttons and links. Elements that use it as a background without being actions are signals, and so is an accent that covers more than 15% of the first screen in a screenshot.

### V-17 Icons are one family

Bad: outline icons with a 1.5 px stroke beside filled icons, at 16, 20 and 24 px in one toolbar. Good: Carbon's icon sizes of 16, 20, 24 and 32 px with one stroke; SF Symbols matched to the weight of the text beside them.

Enforced by: `runners/web`, test `V-17 icons`: inline SVG icons of 8 to 64 px. Several sizes in one group, outline and filled icons on one page, and several stroke widths are signals.

### V-18 One dominant element and one primary action per screen

Bad: the first screen shows two texts at the same largest size, or two filled accent buttons side by side. Good: GOV.UK's one primary button per section; Refactoring UI's advice to emphasise one thing by de-emphasising the rest.

Enforced by: `runners/web`, test `V-18 dominance`: in the first screen the largest text must be unique and at least 1.5 times the next size, and at most one action may use the accent.

### V-19 Proportions come from a declared set

Bad: pictures at 0.75, 1.0, 1.5 and 2.0 on one page; cards of one row at different heights. Good: a few ratios such as 16:9, 3:2 and 1:1. The golden ratio is one allowed choice, not a requirement (Green 1995; McManus et al. 2010).

Enforced by: `runners/web`, test `V-19 proportions`: media ratios off `style.proportions`, or more than three ratios without it, and boxed siblings in one row that differ in height by more than 4 px.

### V-20 The reading path leads to the primary action

Bad: the primary action sits below a large illustration, outside the first screen at 1280 px. Good: headline, lead and action in reading order within the first screen, as on GOV.UK start pages.

Enforced by: `runners/web`, test `V-20 reading-path`. The primary action is the element marked `data-primary`, or the first accent-coloured action after the `h1`. It must be in the first screen and come after the `h1`.

## Deviations and judgement

### V-21 Deviations from conventions are declared; defects cannot be

Bad: an agent adds `margin-left: -37px` to make a headline stand out, and the next agent copies it to three other pages. Good: the hang is declared once with its reason, the way Timothy Samara's *Making and Breaking the Grid* shows a break that works against a visible order.

Enforced by: `runners/web`. Items inside a declared selector move to `declared` with the reason. A deviation against V-01 to V-07 makes the configuration invalid. Test `V-21 style` reports a missing style block and invalid selectors; the report lists every deviation with the number of elements it matched, and a deviation that matches nothing on any route is a signal.

### V-22 The art-director judgement is pairwise, repeated and advisory

Bad: one prompt "rate this design from 1 to 10" on one screenshot, one run, one model; a score that rewards compliance with the conventions above and penalises a deliberately asymmetric layout that works better. Good: the procedure from research on model judges (Zheng et al. 2023, Shi et al. 2024, Prometheus, UICrit): pairwise comparison with reference products, both orders, several runs, a rubric with a description for each score, and regions for every finding.

Enforced by: `runners/art-director/run.sh` and the `art-director` agent, advisory. The page is compared with the references of its site type in `runners/art-director/references.yaml` on eight axes: hierarchy, composition, typography, colour, imagery, craftsmanship, fit to its kind of site, and currency (labelled as taste). Each pair runs in both orders, and disagreement between the orders counts as a tie. A verdict needs a majority of the runs. A finding needs a box and must appear in two thirds of the runs. The judge never sees the deterministic results, and its instructions say that a design that breaks a convention on purpose may win.

## Stylesheets

### V-23 Stylesheets use tokens and low specificity

Bad: `#header .nav > ul li a { margin-top: 13px !important; color: #3a3f47; z-index: 9999; }`. Good: `.nav-link { margin-block-start: var(--space-3); color: var(--color-text-muted); z-index: var(--z-sticky); }`, with raw values only in the tokens file, as Style Dictionary builds it.

Enforced by: `configs/css/stylelint.config.mjs` on changed stylesheets.

### V-24 Layout uses flow, flex and grid with logical properties

Bad: a card nudged with `margin-left: -37px` or `transform: translateY(-3px)`; `float: left` for columns; `padding-left` in a site that will be translated to a right-to-left language. Good: grid and flex with `gap`, component breakpoints through container queries, and logical properties such as `padding-inline-start`.

Enforced by: `configs/css/stylelint.config.mjs` (`csstools/use-logical`, disallowed floats, negative margins and pixel translations).

## Rules and research

The rule IDs map to the candidate rules of research note 09 as follows. V-01 to V-18 keep the numbers of S-VIS-1 to S-VIS-18. V-19 is S-VIS-21, V-20 is S-VIS-23, V-21 joins S-VIS-24 and S-VIS-25, V-22 joins S-VIS-26 to S-VIS-28, V-23 is S-VIS-29 and V-24 is S-VIS-30. S-VIS-19 (complexity tracked against references), S-VIS-20 (balance and symmetry as numbers) and S-VIS-22 (palette harmony by construction) have no check yet; the art director comments on the first two.

## Sources

- Research note 09, visual design quality, composition and layout craft (`research/09-visual-design-composition.md`).
- Principle 3, rules U-08 to U-12, for accessibility, phone widths, placeholders and screenshot baselines.
