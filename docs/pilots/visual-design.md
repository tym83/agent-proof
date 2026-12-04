# Pilot: visual design checks on three sites

The checks of [principle 9](../../principles/09-visual-design.md) ran read-only on three public sites on 2026-12-04: aenix.io, cozystack.io and damn.academy. They are test subjects, not examples. The first run found four kinds of false positives in the kit, which were fixed before the second run; the numbers below come from the second run.

## Setup

Each site got three routes and the light theme; the configurations are in [visual-design/](visual-design/). Axe, the console check and the placeholder check were turned off, because the earlier pilot covers them and the visual checks were the subject here. The kit ran in the development pod. Four checks swept the width from 320 to 1440 px in steps of 40; the other visual checks ran at 360 and 1280 px. Each site took 123 tests. No site has a `style` block, so the conventions used the defaults of the principle and every site got the V-21 signal that the style spec is missing.

## Defects

| Site | Tests | Failed | Defects found |
|---|---|---|---|
| aenix.io | 123 | 8 | V-01: on `/services/` at 640 px the list after the heading "Engagement model" starts 12 px above the heading's bottom edge. V-03 on all three routes at both widths: the consent banner covers the footer link "Privacy policy", and the target of the skip link `#content` scrolls under the sticky header. V-05: "Ready to talk?" wraps onto two lines at 920 to 960 px. |
| cozystack.io | 123 | 2 | V-06 at 1280 px: the layout shift during loading is 0.220 on `/blog/` and 0.162 on `/docs/`, caused by the navigation bar and the sidebar moving after the first paint. |
| damn.academy | 123 | 6 | V-03 on `/` and `/#/courses` at both widths: the target of the skip link `#main` scrolls under the fixed top bar. V-06 on `/`: the layout shift is 0.172 at 1280 px and 0.198 at 360 px, with the top navigation and the catalogue moving. |

The overlap on aenix.io was checked by hand at 640 px: the list's box starts at y=1865 and the heading's box ends at y=1877. The consent banner finding holds as long as the visitor has not answered the banner, which is exactly when the privacy policy is needed.

## Signals

Signals never fail a run. The table counts them per rule over all routes and both widths; the same element at two widths counts twice.

| Rule | aenix.io | cozystack.io | damn.academy |
|---|---|---|---|
| V-06 images without dimensions | 0 | 12 | 0 |
| V-07 blurred or oversized images | 0 | 8 | 0 |
| V-08 spacing off the scale | 4 | 5 | 6 |
| V-09 uneven gaps | 87 | 2 | 4 |
| V-10 edges | 6 | 4 | 0 |
| V-11 type sizes | 13 | 15 | 16 |
| V-12 measure | 104 | 43 | 53 |
| V-13 headings and orphans | 49 | 11 | 2 |
| V-14 space structure | 52 | 25 | 6 |
| V-15 colours | 6 | 6 | 8 |
| V-17 icons | 6 | 0 | 8 |
| V-18 dominance | 3 | 3 | 1 |
| V-21 style spec | 3 | 3 | 3 |
| Total | 333 | 137 | 107 |

The most telling signals per site:

- **aenix.io.** A paragraph in the tinted band on the home page runs at about 144 characters per line, twice the readable measure. The services page uses ten font sizes, among them 11, 12, 13, 14, 15, 16 and 17 px. Headings `h2` come in four styles on one page. The 87 gap signals come mostly from the dropdown items of the main navigation, whose gaps alternate between 2 and 12 px.
- **cozystack.io.** The home page uses 13 font sizes, from 11 to 89.5 px, and 68% of its spacing values lie on a 4 px grid. The two `h2` of the home page differ in size and weight (32 px at 500, 40 px at 800). The carousel picture has 1720 px for 2428 device pixels on a desktop screen at 2x and four times too many on a phone.
- **damn.academy.** Only 43% of the spacing values lie on a 4 px grid, with 36 distinct values on the home page, and the home page uses 15 font sizes. Course tiles mix icons of 28 and 34 px. Three near-identical cream backgrounds (`#f9f6f1`, `#fcf5f6`, `#f3f0e8`) appear on the courses page.

## Art director

The art director compared the first screen of each home page at 1280 px with two references of its site type. cozystack.io, an open-source project, was compared with Vercel and Tailwind CSS; aenix.io, a company site, with Linear and Stripe; damn.academy, an education site, with Exercism and Khan Academy. Each pair ran in both orders and three runs, 36 calls in all, with the default model. The calls cost 2.91 USD together with a trial pair. Every call returned a verdict, and the three reports are valid against the schema.

| Site | Reference | Subject wins | Reference wins | Tie or split |
|---|---|---|---|---|
| cozystack.io | Vercel | hierarchy, imagery, fit | composition, typography, craftsmanship, currency | colour |
| cozystack.io | Tailwind CSS | none | typography, colour, currency | hierarchy, composition, imagery, craftsmanship, fit |
| aenix.io | Linear | none | all axes but fit | fit |
| aenix.io | Stripe | none | hierarchy, composition, typography, colour, craftsmanship, currency | imagery, fit |
| damn.academy | Exercism | typography, currency | hierarchy, composition, imagery, fit | colour, craftsmanship |
| damn.academy | Khan Academy | all axes but imagery | none | imagery |

Findings had to mark a region and appear in two of the three runs. Of the reported findings, 8 survived for cozystack.io, 14 for aenix.io and 10 for damn.academy; 23, 24 and 7 were dropped. The surviving ones overlap with the deterministic checks and go beyond them:

- **cozystack.io.** The lead under the headline leaves "environments." alone on its second line, and the heavy headline is set so tight that letters nearly touch. The circuit-board line art at both sides reads as a generic technology motif. The page has no accent colour, so nothing besides the black button marks the action.
- **aenix.io.** The consent banner covers the bottom of the hero, the note under the call to action and the last tier of the diagram, which V-03 found as well. The headline breaks into four uneven lines. A purple label and the purple "Accept all" button add a second accent next to the blue one. The glowing platform bar competes with the headline for attention.
- **damn.academy.** The hero has no primary button, only inline links in the text, and its right half stays empty. The lead paragraph is long and ends on the single word "browser.". The floating "Report a problem" button lies on top of a course card. A saturated purple card clashes with the calm cream palette.

Position bias showed in the data. The two orders of one run disagreed on 11 of 24 axis verdicts against Tailwind CSS, on 6 against Exercism, on 4 against Stripe, on 1 against Khan Academy and never against Vercel or Linear. Each disagreement counted as a tie, which is why ties dominate the comparison with Tailwind CSS.

## What the pilot changed in the kit

The first run produced false positives that the second run no longer shows:

- Fixed and sticky layers, such as a consent banner or a floating feedback button, were reported as text overlapping the page under them. V-01 now skips them, since V-03 checks what they cover.
- Post titles that share one selector on a blog page were merged into one item, so their widths repeated and the orphan word came from a truncated title. Items are now told apart by their text, and the orphan is the real last word.
- Every paragraph on a 360 px phone was reported as too narrow. The lower bound of the measure now applies only to columns narrower than 80% of the screen.
- Course tiles whose parts are laid out as blocks were measured as one line of 251 characters. V-12 now measures only running text.

The art director's finding about the feedback button on damn.academy shows a gap that the first fix opened. The button covers a corner of a card, but not the centre of the card's link, so V-03 does not report it and V-01 now skips it. A check for fixed layers that cover part of a control is the next step.

On cozystack.io `/blog/`, V-12 still reports a sidebar navigation entry as a paragraph of 103 characters per line; this is a remaining false positive.
