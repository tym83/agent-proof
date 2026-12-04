# 09 — Visual design quality, composition and layout craft

Research date: 2026-12-04. Scope: the gap left by [03-ux-design-personas.md](03-ux-design-personas.md), which covers CLI UX, accessibility, tokens and personas but not whether a page is well composed, well set and well built. This note covers grids and spacing, typography, hierarchy and gestalt, colour, imagery, composition and harmony, style consistency and currency, layout implementation craft, computational aesthetics and VLM-based critique. Stack filter as in 03: Vite/TS static sites and SPAs, Hugo sites, Playwright in `runners/web` (branch `feat/browser-checks`), Stylelint, GitHub Actions.

Verdict legend: **ADOPT** means take as is; **ADAPT** means take the core and change it for our stack; **SKIP** means do not use, with the reason.

Three ideas run through the whole note and shape every rule in the synthesis.

1. **Defects and conventions are different kinds of rule.** A defect (text overlapping text, clipped content, a button wrapping onto two lines, a page that scrolls sideways at 412 px) is wrong in every style and blocks. A convention (8-pt grid, modular type scale, 45–75 character measure, 60-30-10 colour split, rule of thirds) is a default that good designers break on purpose. Conventions are reported as signals and never block.
2. **A deliberate deviation is declared, not argued with.** The project's style spec lists each deviation as a selector, the convention it breaks and the reason ("`.hero h1` breaks the column grid on purpose"). Declared deviations are not reported; undeclared ones are. This is the same mechanism as owner approvals in agent-proof: the exception is visible, named and reviewed once.
3. **The art-director judgement rates the result, not compliance.** A VLM rubric compares screenshots pairwise against chosen reference products, repeats runs, swaps order, and is allowed to prefer a rule-breaking design. It is advisory.

The owner's sites (aenix.io, damn.academy, cozystack.io) appear in this note only as test subjects where the checks found something. They are not references of good design. Every "Good" example and every rubric reference comes from a named design source or a widely recognised product.

---

## Catalog

### A. Grids, alignment and spacing

**Josef Müller-Brockmann, *Grid Systems in Graphic Design*** (Niggli, 1981; publisher page https://www.niggli.ch/en/produkt/grid-systems-in-graphic-design/) — the canonical Swiss-school text: a page is divided into columns, gutters and modules derived from the type size and leading; text and images align to module edges; the grid gives order and makes the hierarchy readable. He presents the grid as a tool that disciplines but does not replace judgement: "The grid system is an aid, not a guarantee" (introduction).
- Checkable core: a small set of column edges that most block-level content snaps to; consistent gutters; module heights tied to the line height.
- Verdict: **ADAPT** — measure edge snapping and gutter consistency as signals; the book itself is the citation for treating the grid as a default, not a law.

**Timothy Samara, *Making and Breaking the Grid*** (Rockport, 2002; 2nd ed. 2017; https://www.quarto.com/books/9781631593260/making-and-breaking-the-grid-second-edition-updated-and-expanded) — half the book shows grid systems, the other half shows deliberate grid-breaking layouts (deconstruction, spatial and conceptual composition) and explains when they work: when the break carries meaning and the rest of the page is ordered enough for the break to be seen.
- Verdict: **ADOPT** as the source for rule class 2 (declared deviations): a break works against a visible order, so a page should have a grid that most elements follow and a few named exceptions.

**Ellen Lupton, *Thinking with Type*** (3rd ed., Princeton Architectural Press, 2024; companion site https://thinkingwithtype.com/) and **Lupton & Phillips, *Graphic Design: The New Basics*** (2nd ed. 2015) — chapters on grid (single-column, multi-column, modular, hierarchical, and breaking the grid), on letter, text and hierarchy, and in *New Basics* on scale, framing, rhythm and balance, figure/ground, layers, transparency.
- Verdict: **ADOPT** as the teaching reference for the composition vocabulary in the VLM rubric (scale, rhythm, figure/ground, framing).

**8-point grid** — practice documented by design teams rather than research: spacing and component sizes in multiples of 8 (half-step 4) because common screen sizes divide by 8 and scaling factors (1.5×, 2×, 3×) stay on whole pixels. Primary references: Material Design layout ("4dp baseline grid, 8dp for components", https://m3.material.io/foundations/layout/understanding-layout/spacing), Bryn Jackson, "The 8-Point Grid" (2016, https://spec.fm/specifics/8-pt-grid). IBM Carbon spacing tokens are 2, 4, 8, 12, 16, 24, 32, 40, 48, 64, 80, 96, 160 px (https://carbondesignsystem.com/elements/spacing/overview/).
- Counter-example: GOV.UK Frontend uses a 5-based responsive spacing scale (0, 5, 10, 15, 20, 25, 30, 40, 50, 60 px; https://design-system.service.gov.uk/styles/spacing/). What matters is one declared scale, not the number 8.
- Verdict: **ADAPT** — require "values come from the declared scale"; default scale 4/8 when none is declared.

**Baseline grid and vertical rhythm** — Bringhurst (below) and the web adaptations (Wenting Zhang, "Aligning type to baseline the right way", 2018; Rob Weychert, "CSS baseline grid" articles). On the web, an exact baseline grid was fragile because CSS line boxes add half-leading above and below the glyphs; the CSS `text-box-trim` / `text-box` properties (CSS Inline Layout Level 3, https://drafts.csswg.org/css-inline-3/#leading-trim) remove that and are shipping in Chromium and Safari (support status at the time of writing: unverified for Firefox).
- Verdict: **ADAPT** — do not require a strict baseline grid; measure vertical spacing as multiples of a rhythm unit (the body line height or the spacing base) as a signal.

**Gestalt grouping** — Wertheimer (1923), Stephen Palmer, "Common region: a new principle of perceptual grouping" (*Cognitive Psychology* 24, 1992, https://doi.org/10.1016/0010-0285(92)90014-S); summary for designers: NN/g, "Proximity principle in visual design" (https://www.nngroup.com/articles/gestalt-proximity/) and "Similarity principle" (https://www.nngroup.com/articles/gestalt-similarity/).
- Checkable core: items that belong together are closer to each other than to items of other groups (proximity); same role means same appearance (similarity); a shared background or border groups more strongly than proximity (common region); shared edges imply relation (alignment, continuity).
- Verdict: **ADOPT** — proximity and similarity are measurable from bounding boxes and computed styles.

### B. Typography

**Robert Bringhurst, *The Elements of Typographic Style*** (4th ed., Hartley & Marks, 2012) — the standard reference. Measure: 45–75 characters for single-column text, 66 considered ideal; 40–50 per column in multi-column text. Leading proportional to measure; a modular scale of sizes (his "a scale of sizes" with musical intervals); limited sizes and faces on a page; hierarchy by as few changes as possible.
- Verdict: **ADOPT** for measure and the principle of a small set of sizes.

**Matthew Butterick, *Practical Typography*** (online book, https://practicaltypography.com/; key pages "Line length" https://practicaltypography.com/line-length.html, "Line spacing" https://practicaltypography.com/line-spacing.html, "Point size" https://practicaltypography.com/point-size.html, "Summary of key rules" https://practicaltypography.com/summary-of-key-rules.html) — web-oriented rules: line length 45–90 characters; line spacing 120–145% of the point size; body text 15–25 px on the web; headings: use space and size sparingly, bold or size, not both plus underline plus caps; avoid more than one or two fonts.
- Verdict: **ADOPT** — the widest accepted band for the web (45–90 ch measure, 1.2–1.45 line height for body).

**Refactoring UI** (Adam Wathan, Steve Schoger, 2018, https://www.refactoringui.com/) — practitioner book for developers: define a type scale and a spacing scale up front and pick only from them; establish hierarchy with weight and colour (de-emphasise secondary text) rather than size alone; start with too much white space and remove; keep line length 45–75 characters; use a palette of greys plus primary plus accents, each with 5–10 shades defined in advance; do not use grey text on coloured backgrounds; fewer borders, more spacing and background contrast.
- Verdict: **ADOPT** — closest to our use case (engineers and agents building pages); most of its advice maps to a measurement.

**Modular type scale** — Tim Brown, "More meaningful typography" (A List Apart, 2011, https://alistapart.com/article/more-meaningful-typography/) and the tool https://www.modularscale.com/: sizes are a base size times powers of a ratio (1.125, 1.2, 1.25, 1.333, 1.5, 1.618). Fluid variants: Utopia (https://utopia.fyi/) interpolates the scale between two viewport widths with `clamp()`.
- Reference scales: Material 3 has 15 type roles from 11 to 57 px (https://m3.material.io/styles/typography/type-scale-tokens); GOV.UK uses 80/48/36/27/24/19/16/14 on desktop (https://design-system.service.gov.uk/styles/type-scale/); Apple HIG Dynamic Type default sizes 34/28/22/20/17/17/16/15/13/12/11 pt (https://developer.apple.com/design/human-interface-guidelines/typography). All three use roughly 8–11 sizes across a whole product and far fewer on one screen.
- Verdict: **ADAPT** — require that sizes come from the declared scale and that adjacent steps on one page differ by at least ~1.125; do not require a specific ratio.

**Font pairing and weights** — Butterick, "Font recommendations" and "Mixing fonts" (https://practicaltypography.com/mixing-fonts.html): one or two families; pair by contrast (serif with sans) not by near-similarity; Lupton on type families and weights. Google Fonts Knowledge, "Pairing typefaces" (https://fonts.google.com/knowledge/choosing_type/pairing_typefaces).
- Verdict: **ADAPT** — measured signals: distinct families ≤ 2 (plus monospace for code), distinct weights ≤ 3 per page.

**Line height for headings vs body** — Butterick (above), Material 3 tokens (headings ~1.1–1.3, body ~1.4–1.5), WCAG 1.4.12 (users must be able to set 1.5 without loss).
- Verdict: **ADOPT** as signal ranges: body 1.3–1.7, headings 1.0–1.3.

**Wrapping and rag** — CSS Text Level 4 `text-wrap: balance` for headings and `text-wrap: pretty` for paragraphs (https://drafts.csswg.org/css-text-4/#text-wrap-style; Chrome blog "CSS text-wrap: balance", https://developer.chrome.com/docs/css-ui/css-text-wrap-balance). They fix orphaned last words in headings without manual `&nbsp;`.
- Verdict: **ADOPT** — a heading whose last line holds one word is a cheap, measurable signal; the fix is one declaration.

### C. Visual hierarchy, density and focal point

**Donis A. Dondis, *A Primer of Visual Literacy*** (MIT Press, 1973, https://mitpress.mit.edu/9780262540292/a-primer-of-visual-literacy/) — vocabulary of visual techniques as pairs: balance/instability, symmetry/asymmetry, regularity/irregularity, simplicity/complexity, unity/fragmentation, economy/intricacy, predictability/spontaneity, and others. Useful because it treats both poles as legitimate choices.
- Verdict: **ADOPT** as rubric vocabulary for the VLM ("the page chooses asymmetry; is the choice consistent?").

**Rudolf Arnheim, *Art and Visual Perception*** (University of California Press, 1954; rev. 1974, https://www.ucpress.edu/books/art-and-visual-perception/paper) — balance as a balance of perceptual forces; visual weight grows with size, colour saturation, isolation, position (higher and right weighs more in his account), and depth; the "structural skeleton" of a rectangle (centre, axes, diagonals) attracts placement.
- Verdict: **ADAPT** — visual weight is the basis of computational balance metrics (below); Arnheim's specific claims about right/top weight are not tested enough to become rules.

**Focal point and reading paths** — NN/g eye-tracking: "F-shaped pattern for reading web content" (Nielsen 2006; updated Pernice 2017, https://www.nngroup.com/articles/f-shaped-pattern-reading-web-content/) shows the F pattern is a failure mode of unstructured text, not a target; "Text scanning patterns: eyetracking evidence" (https://www.nngroup.com/articles/text-scanning-patterns-eyetracking/) lists layer-cake, spotted, marking and commitment patterns. The Z pattern is design folklore with little eye-tracking evidence.
- Verdict: **ADAPT** — use "one dominant element per screen" and "headings and first words carry the meaning" (layer-cake), not F/Z templates.

**Edward Tufte, *The Visual Display of Quantitative Information*** (Graphics Press, 1983; 2nd ed. 2001, https://www.edwardtufte.com/book/the-visual-display-of-quantitative-information/) — data-ink ratio, chartjunk, small multiples, data density. Counter-evidence: Bateman et al., "Useful junk? The effects of visual embellishment on comprehension and memorability of charts" (CHI 2010, https://doi.org/10.1145/1753326.1753716) found embellished charts no worse for interpretation and better recalled.
- Verdict: **ADAPT** — for data graphics only: gridlines lighter than data, no 3D, no dual axes without labels; embellishment is a declared choice, not a defect.

### D. Colour

**Josef Albers, *Interaction of Color*** (Yale, 1963; app and site https://yupnet.org/interactionofcolor/) — a colour is never seen alone; the same swatch reads differently on different grounds; quantity changes perception.
- Verdict: **ADOPT** as the reason to check colours in context (pairs and area shares from screenshots), not only as token values.

**Johannes Itten, *The Art of Color*** (1961; abridged *The Elements of Color*, 1970) — seven contrasts (hue, light-dark, cold-warm, complementary, simultaneous, saturation, extension/proportion) and the colour-wheel harmonies (complementary, split-complementary, triads, tetrads). The "contrast of extension" (Goethe's proportions of area) is the historical basis of the later 60-30-10 heuristic.
- Verdict: **ADAPT** — harmony schemes are vocabulary for the declared palette and the VLM rubric; they are not tested as laws.

**Measured colour harmony and preference** — Palmer & Schloss, "An ecological valence theory of human color preference" (*PNAS* 107(19), 2010, https://doi.org/10.1073/pnas.0913110107): average preference for a colour follows the average liking of objects associated with it; preferences vary by person and culture. Schloss & Palmer, "Aesthetic response to color combinations: preference, harmony, and similarity" (*Attention, Perception & Psychophysics*, 2011, https://doi.org/10.3758/s13414-010-0027-0): harmony ratings rise with hue similarity; preference for a pair is not the same as its harmony; figure-ground lightness contrast raises preference. Ou & Luo, "A colour harmony model for two-colour combinations" (*Color Research & Application*, 2006) is a quantitative harmony model in CIELAB.
- Verdict: **ADAPT** — evidence supports analogous palettes plus strong lightness contrast between figure and ground as a safe default; no evidence that complementary or triadic schemes are "better" in general.

**60-30-10 rule** — interior-design rule of thumb (dominant 60%, secondary 30%, accent 10% of area). No empirical source found; it descends from Itten's contrast of extension.
- Verdict: **ADAPT** as a measured signal from screenshots (accent area share), never a gate.

**Perceptual colour spaces and palettes** — Björn Ottosson, "A perceptual color space for image processing" (Oklab, 2020, https://bottosson.github.io/posts/oklab/); CSS Color Level 4 `oklch()` (https://www.w3.org/TR/css-color-4/#ok-lab); Evil Martians, "OKLCH in CSS: why we moved from RGB and HSL" (2022, https://evilmartians.com/chronicles/oklch-in-css-why-quit-rgb-hsl); Stripe, "Designing accessible color systems" (2019, https://stripe.com/blog/accessible-color-systems): build shades with even perceptual lightness steps so contrast is predictable across hues.
- Verdict: **ADOPT** — the declared palette is stored and compared in OKLCH; distance from the palette is measured as ΔE in OKLab.

**Colour roles** — Material 3 colour roles (primary, secondary, tertiary, surface, error, each with an "on-" pair; https://m3.material.io/styles/color/roles), Carbon colour tokens by role (https://carbondesignsystem.com/elements/color/tokens/), Refactoring UI palette advice.
- Verdict: **ADOPT** — colours on the page resolve to role tokens; one accent role marks the primary action.

### E. Composition laws and proportion

**Rule of thirds** — photographic convention. Evidence is weak: Amirshahi, Hayn-Leichsenring, Denzler & Redies, "Evaluating the rule of thirds in photographs and paintings" (*Art & Perception* 2(1–2), 2014, https://doi.org/10.1163/22134913-00002024) found the rule did not distinguish highly rated from other images (finding stated from memory of the abstract; unverified in full text).
- Verdict: **SKIP** as a rule; keep as VLM vocabulary only.

**Golden ratio and modular proportions** — Le Corbusier, *Le Modulor* (1948/1950), a proportion system on φ and human dimensions; modular type scales use φ as one ratio among many. Evidence for a universal preference for φ is weak: Christopher Green, "All that glitters: a review of psychological research on the aesthetics of the golden section" (*Perception* 24, 1995, https://doi.org/10.1068/p240937; text https://www.yorku.ca/christo/papers/goldrev3.htm); McManus, Cook & Hunt, "Beyond the golden section and normative aesthetics: why do individuals differ so much in their aesthetic preferences for rectangles?" (*i-Perception*, 2010, https://doi.org/10.1068/i0484) — individual differences dominate.
- Verdict: **ADAPT** — a declared proportion set (for example 1:1, 4:3, 3:2, 16:9 for media; a modular ratio for type) gives consistency; φ has no special status.

**Balance, symmetry, rhythm, unity and variety, figure-ground, scale contrast, negative space** — Arnheim, Dondis, Lupton & Phillips (above); Wong, *Principles of Two-Dimensional Design* (1972). These are the classical composition principles; they are judgements about the whole and only partly measurable (balance, symmetry, density, repetition of component sizes).
- Verdict: **ADAPT** — measurable parts become signals (S-VIS-20 to S-VIS-22); the rest goes into the VLM rubric vocabulary.

**When breaking the rules works** — Müller-Brockmann's "aid, not a guarantee"; Samara's second half; Lupton, *Thinking with Type*, section "Grid" including grid-breaking examples; David Carson, *The End of Print* (Chronicle Books, 1995) — Ray Gun magazine layouts that broke legibility conventions on purpose for an audience that read them as identity; Stefan Sagmeister, *Made You Look* (2001) and *Things I Have Learned in My Life So Far* (2008) — expressive, handmade typography for culture clients. In product design the same tension appears as consistency vs expressiveness: IBM Carbon defines two type sets, "productive" for dense task screens and "expressive" for marketing and storytelling (https://carbondesignsystem.com/elements/typography/overview/); Material 3 Expressive (2025, https://m3.material.io/blog/building-with-m3-expressive) adds larger, bolder shape and type options for emotional moments and reports user research behind them.
- Verdict: **ADOPT** — the basis for declared deviations and for a VLM judge that can prefer a rule-breaking design. Consistency rules apply within a register (productive vs expressive), and the style spec says which pages use which.

### F. Design systems as references

**Apple Human Interface Guidelines** (https://developer.apple.com/design/human-interface-guidelines/) — borrow: Dynamic Type size ladder as a reference scale; layout margins and safe areas; hierarchy by weight and colour; SF Symbols' rule that icons match the weight and size of adjacent text (https://developer.apple.com/design/human-interface-guidelines/sf-symbols). Skip: platform-specific materials (Liquid Glass).
- Verdict: **ADAPT**.

**Material Design 3** (https://m3.material.io/) — borrow: 4/8 dp spacing, type-scale tokens, colour roles with "on-" pairs, shape scale (corner radii from a small set), elevation as a few levels. Skip: the visual style itself.
- Verdict: **ADAPT**.

**IBM Carbon** (https://carbondesignsystem.com/) — borrow: the 2x Grid (16 columns, gutters and margins defined per breakpoint, https://carbondesignsystem.com/elements/2x-grid/overview/), spacing tokens, productive vs expressive type sets, icon rules (16/20/24/32 px sizes, consistent stroke, https://carbondesignsystem.com/elements/icons/usage/).
- Verdict: **ADOPT** as the most explicit published grid and spacing spec.

**GOV.UK Design System** (https://design-system.service.gov.uk/) — borrow: body text in a two-thirds column (measure control by layout, https://design-system.service.gov.uk/styles/layout/); responsive type and spacing scales; few sizes; one primary button per page section; evidence from user research behind each pattern.
- Verdict: **ADOPT** for measure, scale and "one primary action".

**Vercel Geist** (https://vercel.com/geist/introduction) and **Linear**, "How we redesigned the Linear UI" (2024, https://linear.app/now/how-we-redesigned-the-linear-ui) — current product-UI references: small type scale, neutral greys in a perceptual space (Linear generates its theme in LCH from three variables), one accent, dense but aligned layouts. **Stripe** (https://stripe.com, colour-system article above) — a long-standing reference for marketing pages with consistent grid and gradients used as brand, not decoration.
- Verdict: **ADAPT** — candidate references for the pairwise VLM rubric of developer-tool marketing and dashboards; their docs are the citable part, the visual judgement is taste.

### G. Style specification and currency

**Style tiles** — Samantha Warren (https://styletil.es/): one page with fonts, colours, interface elements and imagery that defines a visual language without designing pages. **Design tokens** — W3C Design Tokens Community Group format (https://www.designtokens.org/, spec https://tr.designtokens.org/format/; a first stable version was announced in 2025, unverified), tooling Style Dictionary (https://styledictionary.com/). **Brand guidelines** — e.g. GOV.UK brand and typography pages, Atlassian Design (https://atlassian.design/foundations).
- Verdict: **ADOPT** — the project's style spec = tokens file (machine-readable scales, palette, radii, icon set) + a style tile screenshot + a deviations list. Checks read the tokens file.

**Era markers and dated styles** — NN/g, "Flat design: its origins, its problems, and why flat 2.0 is better for users" (2015, https://www.nngroup.com/articles/flat-design/), "Skeuomorphism" (https://www.nngroup.com/articles/skeuomorphism/), "Neumorphism and usability" (2020, https://www.nngroup.com/articles/neumorphism/), "Glassmorphism" (2022, https://www.nngroup.com/articles/glassmorphism/); "Corporate Memphis" illustration style (Facebook's Alegria, 2017; widely criticised from about 2020; https://en.wikipedia.org/wiki/Corporate_Memphis). Commonly cited period markers (taste, with approximate dates): heavy skeuomorphic textures (until iOS 7, 2013); long shadows and flat pastel icons (2013–2015); generic stock-photo heroes with people pointing at laptops (2008–2016); flat "blob people" illustrations (2017–2021); neumorphic soft shadows (2020); purple-to-blue gradients with glowing grid or orb backgrounds on dark (2023–2025 AI and devtool landing pages); typefaces tied to periods (Helvetica Neue Light hero text 2013–2015, Montserrat or Poppins geometric headings 2016–2020, Inter everywhere 2020–2025).
- Verdict: **ADAPT** — era markers go into the VLM rubric as a checklist the model reports against, explicitly labelled taste; never a gate.

**Awwwards** (https://www.awwwards.com/) — juried showcase with criteria design, usability, creativity, content. Useful as a source of current, expressive references; biased toward agency showcase sites with heavy motion.
- Verdict: **ADAPT** — pick 3–5 references per site type from it or from the products above, freeze screenshots, and use them in pairwise judging; do not use its scores.

### H. Research on aesthetics and computational metrics

**Aesthetic-usability effect** — Kurosu & Kashimura, "Apparent usability vs. inherent usability" (CHI 1995 short paper, https://doi.org/10.1145/223355.223680); Tractinsky, Katz & Ikar, "What is beautiful is usable" (*Interacting with Computers* 13(2), 2000, https://doi.org/10.1016/S0953-5438(00)00031-X): perceived aesthetics correlated with perceived usability before and after use of an ATM simulation. Counter-evidence: Hassenzahl, "The interplay of beauty, goodness, and usability in interactive products" (*Human-Computer Interaction* 19, 2004) and Tuch, Roth, Hornbæk, Opwis & Bargas-Avila, "Is beautiful really usable? Toward understanding the relation between usability, aesthetics, and affect in HCI" (*Computers in Human Behavior* 28, 2012, https://doi.org/10.1016/j.chb.2012.03.010): poor usability lowered post-use aesthetic ratings, so the effect runs both ways.
- Verdict: **ADOPT** as motivation; it argues that visual quality is part of acceptance, not a reason to trade usability for looks.

**First impressions** — Lindgaard, Fernandes, Dudek & Brown, "Attention web designers: you have 50 milliseconds to make a good first impression!" (*Behaviour & Information Technology* 25(2), 2006, https://doi.org/10.1080/01449290500330448): visual-appeal ratings after 50 ms correlated highly with ratings after 500 ms. Tuch, Presslaber, Stöcklin, Opwis & Bargas-Avila, "The role of visual complexity and prototypicality regarding first impression of websites" (*IJHCS* 70(11), 2012, https://research.google/pubs/pub38315/): low visual complexity and high prototypicality (looking like a typical site of its category) were judged most appealing, with complexity effects present at 17 ms.
- Verdict: **ADOPT** — supports judging the first viewport separately and supports "prototypicality" as a rubric item (a docs site should look like a docs site).

**Visual complexity and colourfulness** — Reinecke, Yeh, Miratrix, Mardiko, Zhao, Liu & Gajos, "Predicting users' first impressions of website aesthetics with a quantification of perceived visual complexity and colorfulness" (CHI 2013, https://kgajos.seas.harvard.edu/papers/reinecke13aesthetics.pdf): image metrics predicted perceived complexity and colourfulness, which in turn predicted appeal; preference peaks at moderate complexity. Reinecke & Gajos, "Quantifying visual preferences around the world" (CHI 2014, https://doi.org/10.1145/2556288.2557052): about 40,000 LabintheWild participants; optimal complexity and colourfulness differ by country, age and education.
- Verdict: **ADAPT** — complexity and colourfulness are tracked against the page's own baseline and the references, not against a universal threshold.

**Computational aesthetics metrics** — Ngo, Teo & Byrne, "Modelling interface aesthetics" (*Information Sciences* 152, 2003, https://doi.org/10.1016/S0020-0255(02)00404-8): 13 layout measures from object bounding boxes (balance, equilibrium, symmetry, sequence, cohesion, unity, proportion, simplicity, density, regularity, economy, homogeneity, rhythm) and an aggregate "order and complexity". Miniukovich & De Angeli, "Quantification of interface visual complexity" (AVI 2014; models explained about half the variance of perceived complexity and aesthetics) and "Computation of interface aesthetics" (CHI 2015, https://doi.org/10.1145/2702123.2702575; eight metrics including colourfulness, symmetry, clutter, figure-ground contrast, edge congestion). Zen & Vanderdonckt, "Towards an evaluation of graphical user interfaces aesthetics based on metrics" (RCIS 2014, QUESTIM tool). Moshagen & Thielsch, "Facets of visual aesthetics" (*IJHCS* 68, 2010; VisAWI questionnaire with four facets simplicity, diversity, colourfulness, craftsmanship, https://doi.org/10.1016/j.ijhcs.2010.05.006).
- Verdict: **ADAPT** — implement a few bounding-box metrics (balance, symmetry, density, alignment points, size homogeneity) as trend signals; use the VisAWI facets as the VLM rubric's axes ("craftsmanship" maps to our defect rules).

**Aalto Interface Metrics (AIM)** — Oulasvirta et al., "Aalto Interface Metrics (AIM): a service and codebase for computational GUI evaluation" (UIST 2018 Adjunct, https://doi.org/10.1145/3266037.3266087; service https://interfacemetrics.aalto.fi/; code https://github.com/aalto-ui/aim). About 17 metrics from screenshots and DOM: colour (count of distinct colours, colourfulness, WAVE colour preference), perceptual fluency (edge density, contour congestion, figure-ground contrast, symmetry, white space), visual guidance (saliency models), accessibility (contrast).
- Verdict: **ADAPT** — reuse its metric definitions (the code is open, Python) in a CI step over our Playwright screenshots; do not depend on the hosted service (availability, and it uploads pages).

### I. LLM and VLM design critique

**Duan, Warner, Li & Hartmann, "Generating automatic feedback on UI mockups with large language models"** (CHI 2024, https://doi.org/10.1145/3613904.3642782) — a Figma plugin that asks GPT-4 to evaluate mockups against heuristics. Designers found much of the feedback useful, but the model produced wrong or vague findings and missed issues that need the visual layout; it worked better on text and structure than on visual properties.
- Verdict: **ADOPT** as the evidence for "VLM as inspector with rubric, findings checked".

**UICrit** — Duan, Chen, Li, Hartmann & Li, "UICrit: enhancing automated design evaluation with a UI critique dataset" (UIST 2024, https://arxiv.org/abs/2407.08850; data https://github.com/google-research-datasets/uicrit): 3,059 critiques with bounding boxes and aesthetics/usability/quality ratings on 983 mobile screens from seven designers. Few-shot examples from the dataset plus visual prompting (marking regions) improved LLM critique quality by 55% over the baseline; LLMs alone did not match designers. Follow-up: "Visual prompting with iterative refinement for design critique generation" (2024, https://arxiv.org/abs/2412.16829).
- Verdict: **ADOPT** — few-shot anchors with bounding boxes and region marking are the method for our rubric.

**UIClip** — Wu, Peng, Li, Swearngin, Bigham & Nichols, "UIClip: a data-driven model for assessing user interface design" (UIST 2024, https://arxiv.org/abs/2404.12500; https://uimodeling.github.io/uiclip): a CLIP-based model fine-tuned on mostly synthetic pairs plus designer ratings scores screenshots for design quality and agreed with designer rankings better than much larger general VLMs, which performed poorly on pairwise quality judgements (the comparison is reported in the paper; I did not verify the exact numbers).
- Verdict: **ADAPT** — evidence that general VLMs are weak at fine quality ranking; a small specialised scorer is a candidate second opinion; mobile-only training data limits fit for desktop marketing pages.

**LLM-as-judge reliability** — Zheng et al., "Judging LLM-as-a-judge with MT-Bench and Chatbot Arena" (NeurIPS 2023 Datasets and Benchmarks, https://arxiv.org/abs/2306.05685): position bias, verbosity bias, self-preference; mitigation by swapping order and counting disagreement as a tie. Shi et al., "Judging the judges: a systematic study of position bias in LLM-as-a-judge" (2024, https://arxiv.org/abs/2406.07791): position bias is systematic, varies by judge and task. Kim et al., "Prometheus: inducing fine-grained evaluation capability in language models" (ICLR 2024, https://arxiv.org/abs/2310.08491): score rubrics with a description for each score level ("anchored scales") and a reference answer raise agreement with humans. Liu et al., "G-Eval" (2023, https://arxiv.org/abs/2303.16634): step-by-step form filling and averaging over samples stabilise scores.
- Verdict: **ADOPT** — pairwise with swapped order, anchored scales with per-level descriptions and reference images, ≥3 repeats and two model families, aggregate by majority.

---

## Field observations on the owner's sites (test subjects)

Measured on 2026-12-04, read-only, in a desktop Chrome window 1470 px wide, with a script reading computed styles and bounding boxes, plus a same-origin iframe swept over widths 320–1440 px in 16 steps. No login, no forms. These are probes of what the checks would report, not CI results; CI runs the same measurements in the Playwright container.

| Area | Page | Observed | What a rule would say |
|---|---|---|---|
| Type sizes | https://aenix.io/ | 16 distinct font sizes on one page: 10.5, 11, 11.5, 12, 13, 14, 15, 16, 17, 18, 19, 21, 24, 30, 42 px. `h3.card-title` is 19 px in one card group and 17 px in another; nav links 13 px, dropdown links 13 and 15 px | S-VIS-11: sizes off any scale and near-duplicates (13/14/15, 17/18/19) that do not read as distinct steps |
| Type sizes | https://damn.academy/ | 16 distinct sizes, mostly rem fractions: 11.84, 12.48, 12.8, 13.6, 13.76, 14.4, 14.72, 15.2, 16, 16.32, 16.8, 19.52, 21.12 … px | S-VIS-11: neighbouring sizes differ by 1–2%, below any modular step |
| Weights | https://cozystack.io/ | six weights (400, 500, 600, 700, 800, 900) in one family; two `h2` on the same page styled differently ("Screenshots" 32 px/500, other `h2` 40 px/800) | S-VIS-11 (≤ 3 weights) and S-VIS-13 (same level, same style) |
| Measure | https://aenix.io/ | paragraph "They combine. A provider adds GPU-as-a-Service…" runs at about 113 characters per line (16 px, 1140 px wide) | S-VIS-12: above 90 ch |
| Measure | https://damn.academy/ | footer note "Прогресс сохраняется в этом браузере…" at about 132 characters per line (13.76 px) | S-VIS-12 |
| Measure | https://cozystack.io/ | intro paragraphs at 79–81 ch (16 px) | S-VIS-12: inside Butterick's 90, above Bringhurst's 75 — a signal only |
| Spacing | https://damn.academy/ | 36 distinct margin/padding/gap values; only 32% are multiples of 4 (values include 5, 7, 9, 13.8, 14.4, 19.5, 26, 34) | S-VIS-8: no visible spacing scale |
| Spacing | https://aenix.io/ | 28 distinct values; 62% multiples of 4 (off-scale: 2, 5, 6, 10, 13, 14, 18, 22) | S-VIS-8 |
| Spacing | https://cozystack.io/ | 28 distinct values; 67% multiples of 4 (off-scale: 3, 5, 6, 10, 14, 18, 22, 26, 90) | S-VIS-8 |
| Alignment | https://aenix.io/ | hero `h1`, lead and "Book a call" start at x=167; the next section's `h2` "Pick your platform" and its tabs start at x=165 — a 2 px near-miss between sections | S-VIS-10: near-miss edges are almost never intended |
| Alignment | https://cozystack.io/ | 28 text blocks at x=127 and one at x=126 | S-VIS-10 near-miss |
| Text colours | https://damn.academy/ | 31 distinct computed text colours (lab() values, many within a few ΔE of each other) | S-VIS-15: colours not resolving to a small token set (needs ΔE grouping to confirm how many are intentional) |
| Wrapping | https://aenix.io/ at 320 and 360 px | "Book a call →" and "Explore platform →" wrap onto two lines; `h2` "Ready to talk?" leaves "talk?" alone on the last line | S-VIS-5 (defect) and S-VIS-13 (signal) |
| Wrapping | https://cozystack.io/ at 800–1024 px | the `h1` leaves its last word alone on the last line; at 320 and 560 px the `h2` "See the console before you install anything" does the same | S-VIS-13 |
| Overflow and CLS | all three home pages | no horizontal overflow at any width 320–1440; CLS 0 at every width on cozystack.io | S-VIS-4 and S-VIS-6 pass |
| Sticky and z-index | all three | one sticky or fixed header each (53–73 px), damn.academy also a fixed "Сообщить о проблеме" button; z-index values few (cozystack 1/2/32; damn.academy −1/30/39/100) | S-VIS-3 would test anchor targets and occlusion; not run |

Two false positives in the probe shaped the checks below. First, comparing bounding boxes of inline elements reported overlap between two links on adjacent lines on damn.academy, because a wrapped inline element's bounding box spans both lines; the overlap check must use per-line `getClientRects()` of text nodes. Second, counting line boxes in a button reported "Live Demo" on aenix.io as wrapped because its dropdown arrow SVG sits on a different line box; the wrap check must count only text-node line rects.

---

## Synthesis

### Rule classes and the style spec

Every candidate rule has a class.

- **Defect** — wrong in any style. Fails the check. Can be suppressed only through the existing `ignore` entry with a reason (as for U-09), which a reviewer sees.
- **Convention** — a default from the sources above. Reported as a signal with numbers and a screenshot; never fails the run. Silenced by a declared deviation.
- **Judgement** — a VLM rubric over screenshots. Advisory comment; never blocks.

The style spec is a file in the project, read by the site check. Proposed shape, as an extension of `agent-proof-web.yaml`:

```yaml
style:
  tokens: design/tokens.json            # DTCG format: colour, spacing, size, radius, z-index
  register: {default: productive, expressive: ["/", "/tour-2026/"]}
  spacing: {base: 4, scale: [0, 4, 8, 12, 16, 24, 32, 48, 64, 96]}
  type: {scale: [12, 14, 16, 18, 20, 24, 30, 36, 48, 60], families: 2, weights: [400, 600, 700]}
  measure: {min: 45, max: 75, hardMax: 90}
  grid: {columns: 12, maxWidth: 1200, gutter: 24}
  references:                           # for the art-director rubric, frozen screenshots
    - {name: Linear home, file: refs/linear-home-1280.png}
    - {name: GOV.UK service page, file: refs/govuk-start-1280.png}
  deviations:
    - selector: ".hero h1"
      convention: S-VIS-10
      reason: Headline hangs into the left margin on purpose, Swiss-style.
    - selector: ".pricing .amount"
      convention: S-VIS-11
      reason: Price uses a display size outside the scale.
```

A deviation names a selector, the convention it breaks, and why. Elements matching the selector are excluded from that convention's signal. A deviation against a defect rule is refused. The report lists all declared deviations, so the reviewer sees the exceptions once, as with approvals.

### Layout defects (block)

**S-VIS-1. Text does not overlap text or controls.** Class: defect.
- Bad: at 768 px a card title runs under the price badge; a hero lead sits on top of an illustration's labels.
- Good: blocks are laid out by flex or grid flow; text placed over an image sits on a scrim and is declared (`deviations` with `S-VIS-1` is refused, so overlap of text on media is allowed only for elements marked `data-overlay`).
- Verify: Playwright at each viewport: collect per-line rects of every visible text node (`Range.getClientRects()`), and rects of every `a, button, input, select, textarea`; report pairs that intersect by more than 2 px in both axes where neither element contains the other and neither carries `data-overlay`. Attach a cropped screenshot of each pair. Test title `S-VIS-1 overlap <route> [<viewport>]`.

**S-VIS-2. Content is not clipped.** Class: defect.
- Bad: a table cell with `overflow: hidden` cuts "Kubernetes 1.3" from "Kubernetes 1.33"; a two-line card description cut by a fixed height; `text-overflow: ellipsis` on a field the user must read in full with no `title` or expansion.
- Good: containers grow with content; truncation only where the full text is available (tooltip, `title`, details link) and the element is marked `data-truncate`.
- Verify: for every element with `overflow` other than `visible` or with `text-overflow: ellipsis` or `-webkit-line-clamp`, compare `scrollWidth/scrollHeight` with `clientWidth/clientHeight` (+1 px); report unless `data-truncate` is set and the full text is in `title`, `aria-label` or an expandable region. Also report text nodes whose rects lie partly outside an ancestor with `overflow: hidden`.

**S-VIS-3. Nothing covers interactive elements or anchored content.** Class: defect.
- Bad: a sticky header hides the heading a table-of-contents link jumps to; a cookie bar covers the "Submit" button at 360 px; a dropdown opens under the next section because of a z-index fight.
- Good: `scroll-padding-top` equals the sticky header height; overlays reserve space or can be dismissed; z-index comes from a token scale (base, dropdown, sticky, overlay, modal, toast).
- Verify: (a) for each interactive element in the viewport after scrolling it into view, `document.elementFromPoint` at its centre returns the element or a descendant; (b) for each in-page anchor `a[href^="#"]`, navigate to it and assert the target's top ≥ bottom of every fixed or sticky element; (c) open each `details`, menu button and `[aria-haspopup]` and repeat (a) on the opened panel. Complements WCAG 2.4.11 in S-GUI-3/U-08.

**S-VIS-4. The layout holds at every width from 320 to 1440 px.** Class: defect.
- Bad: the page passes at 360 and 1280 but a three-column card row overflows at 860 px; a nav switches to the burger at 1024 while links already overlap at 1040.
- Good: layouts based on intrinsic sizing (`grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr))`, `flex-wrap`, `clamp()`), component-level container queries, breakpoints chosen where the content breaks.
- Verify: sweep the viewport from 320 to 1440 px in 40 px steps (20 px for release gates) and at each width run the cheap checks: horizontal overflow (`scrollWidth > clientWidth`, U-09), S-VIS-1, S-VIS-2, S-VIS-5. Report the first failing width and the element. Full screenshots only at failing widths. The probe of the three sites shows this is fast with one page and a resized viewport.

**S-VIS-5. Buttons and short labels do not wrap, and controls are not squashed.** Class: defect.
- Bad: "Explore platform →" breaks onto two lines inside a pill button at 320–360 px (observed on aenix.io); a form label squeezed to 40 px wide wraps one letter per line; a tab label overlaps its neighbour.
- Good: button rows wrap as whole buttons (`flex-wrap: wrap` on the row, `white-space: nowrap` on the label) or stack full-width on phones, as in GOV.UK's button group (https://design-system.service.gov.uk/components/button/).
- Verify: for `button`, `[role=button]`, `a` with a button class, tabs, chips, badges and labels: count distinct `top` values among per-line rects of their text nodes only (not icons); more than one is a defect unless the element is marked `data-multiline`. For form labels and controls: rendered width ≥ the width of the longest word plus padding.

**S-VIS-6. The layout does not shift while loading.** Class: defect.
- Bad: web fonts swap and push the hero down; an image without dimensions loads and moves the "Book a call" button 300 px.
- Good: `width` and `height` attributes (or `aspect-ratio`) on every image and embed; `font-display: optional` or metric-compatible fallbacks (`size-adjust`); reserved space for banners.
- Verify: Playwright collects `layout-shift` entries via `PerformanceObserver({type: 'layout-shift', buffered: true})` after load and settle; CLS ≥ 0.1 fails (web.dev threshold, https://web.dev/articles/cls), at phone and desktop width. Also report `img` and `iframe` without both dimension attributes and without `aspect-ratio`.

**S-VIS-7. Images keep their proportions and are sharp but not oversized.** Class: defect for distortion (already U-10), signal for resolution.
- Bad: a 3:2 photo stretched into a 16:9 box; a 400 px logo rendered at 800 CSS px on a 2× screen (blurred); a 4000 px PNG rendered at 300 px.
- Good: `object-fit: cover` with a deliberate `object-position`; `srcset`/`sizes` or Hugo image processing for anything wider than 400 px; aspect ratios from a declared set (S-VIS-21).
- Verify: distortion as in U-10. Resolution: `naturalWidth ≥ renderedWidth × devicePixelRatio × 0.9` at the 2× desktop project, and `naturalWidth ≤ renderedWidth × DPR × 2.5` (waste), reported as signals with bytes.

### Grid, spacing and alignment (conventions)

**S-VIS-8. Spacing values come from one scale.** Class: convention.
- Bad: 36 distinct margin/padding/gap values with 5, 7, 9, 13.8, 14.4, 19.5 px among them (observed on damn.academy).
- Good: Carbon spacing tokens (2–160 px), Material's 4/8 dp, or GOV.UK's 5-based scale, declared in tokens and used through CSS variables.
- Verify: Playwright collects computed `margin-*`, `padding-*`, `gap`, `row-gap`, `column-gap` of visible elements; report the share of values in `style.spacing.scale` (default: multiples of 4 up to 96, then of 8), the list of off-scale values with one example selector each, and the count of distinct values. Signal threshold: below 90% on-scale. Stylelint (S-VIS-29) prevents new raw values.

**S-VIS-9. Siblings in one group have equal gaps.** Class: convention.
- Bad: in a row of four cards the gaps are 24, 24, 22 and 26 px; list items alternate 12 and 14 px.
- Good: the container owns the spacing (`gap` on flex or grid, or a "stack" utility with `> * + *`), never per-child margins.
- Verify: for each element with ≥ 3 visible children laid out in one direction, compute gaps between consecutive child boxes along the main axis; report containers where max − min gap > 2 px. Also report children that carry their own outer margin inside a `display: flex|grid` parent with `gap` (mixed mechanisms).

**S-VIS-10. Edges snap to a few columns, and there are no near-misses.** Class: convention, with near-misses reported as "likely defect".
- Bad: hero text at x=167, next section at x=165 (observed on aenix.io); 30 distinct left edges on a simple landing page.
- Good: one content container and a column grid (Carbon 2x Grid, Bootstrap/Docsy container) so section content starts on the same column edges; deliberate hangs declared.
- Verify: collect left edges of block-level text and media boxes in the first three viewports; cluster with 4 px tolerance. Report (a) the number of clusters (signal; compare with `style.grid.columns + 1`), (b) any two clusters 1–3 px apart that both contain ≥ 2 elements (near-miss; reported first, as it is almost never intended), (c) edges that are not on a column line when `style.grid` is declared. Same for right edges of justified containers and for vertical centre lines of centred layouts.

**S-VIS-14. Space shows structure: more space between groups than within them.** Class: convention.
- Bad: the gap between a heading and its paragraph (32 px) is larger than between that paragraph and the next section's heading (24 px), so the heading reads as belonging to the previous block.
- Good: Refactoring UI and NN/g proximity: heading closer to its content than to the content above; section spacing a clear step larger than in-section spacing (for example 64 vs 24 px).
- Verify: for each heading, measure space above (to the previous block) and below (to the next block); report headings where `above / below < 1.5`. For each section landmark, report when inter-section spacing ≤ the largest intra-section gap.

### Typography (conventions)

**S-VIS-11. Few sizes, few weights, few families, from a scale.** Class: convention.
- Bad: 16 sizes on one page including 13/14/15 and 17/18/19 px (observed on aenix.io); six weights in one family (cozystack.io).
- Good: GOV.UK uses 8 sizes across the whole system; Material 3 15 roles across a whole product; a single marketing page typically uses 5–7. Refactoring UI: pick from the scale.
- Verify: Playwright counts distinct computed `font-size` (rounded to 0.5 px), `font-weight` and first `font-family` over visible text nodes. Signals: sizes > 8 per page, any two used sizes with ratio < 1.1 (near-duplicates), sizes not in `style.type.scale` (with ± 0.5 px, and with fluid `clamp()` sizes checked at the two scale anchor widths), weights > 3, families > 2 plus monospace.

**S-VIS-12. Body text has a readable measure and leading.** Class: convention, with a hard upper limit.
- Bad: a 113-character line at 16 px (aenix.io) or 132 characters at 13.76 px (damn.academy).
- Good: GOV.UK two-thirds column; `max-width: 65ch` on prose (Bringhurst 45–75, Butterick up to 90); line height 1.4–1.6 for body.
- Verify: for `p`, `li`, `dd`, `blockquote` with ≥ 100 characters: measure = content-box width ÷ width of "0" in that font (canvas `measureText`), reported with the real average characters per line (text length ÷ line count) because `ch` overestimates for proportional fonts. Signal outside 45–75; report as "likely defect" above 90 (Butterick's limit). Line height ratio: body 1.3–1.7, headings 1.0–1.3.

**S-VIS-13. Headings are consistent and wrap cleanly.** Class: convention.
- Bad: two `h2` on one page in different size and weight (cozystack.io); a heading whose last word stands alone ("talk?" at 320 px on aenix.io, "Kubernetes" at 800–1024 px on cozystack.io).
- Good: one style per heading level per register; `text-wrap: balance` on headings and `text-wrap: pretty` on paragraphs (CSS Text 4).
- Verify: group headings by level and register, report levels with more than one computed (size, weight, family) triple; for `h1`–`h3` with ≥ 3 words and ≥ 2 lines, report when the last line holds one word, at every width in the S-VIS-4 sweep; Stylelint can require `text-wrap: balance` on heading selectors via a custom `declaration-property-value-allowed-list` check in the base stylesheet.

### Hierarchy, density and focal point (conventions)

**S-VIS-18. One dominant element per screen and one primary action.** Class: convention.
- Bad: the first viewport has two equally large headlines, or three filled accent buttons side by side.
- Good: GOV.UK's one primary button per section; Refactoring UI: one thing emphasised, others de-emphasised.
- Verify: in the first viewport at each width, the largest text element is unique and its size ≥ 1.5 × the next text size; count elements whose background is the accent role colour and that are buttons or links — more than one in the first viewport is a signal. The VLM rubric (S-VIS-27) judges whether the dominant element is the right one.

**S-VIS-19. Density and visual complexity are tracked against references.** Class: convention.
- Bad: a release adds three badges, two banners and a carousel to the first viewport; complexity rises 40% with no one noticing.
- Good: complexity similar to the chosen references for the site type (Tuch et al. 2012: low complexity, high prototypicality is judged most appealing at first sight).
- Verify: from the first-viewport screenshot compute AIM-style metrics (edge density, number of distinct colours after quantisation, white-space share, number of leaf elements and their area share); store per route and compare with the previous baseline and the references. Report changes above 20% as signals in the PR comment.

**S-VIS-20. Balance and symmetry are measured, not prescribed.** Class: convention (trend only).
- Bad: a two-column hero where all weight sits in the left half and the right is empty without intent.
- Good: either a clear axis (centred layouts such as GOV.UK start pages) or a deliberate asymmetric balance (Swiss-style asymmetry, Müller-Brockmann).
- Verify: Ngo et al. 2003 balance and symmetry from leaf element boxes weighted by area (and optionally by luminance contrast from the screenshot), per viewport; tracked as numbers with the screenshot, no threshold. Large changes go to the VLM for comment.

### Colour, imagery and icons (conventions)

**S-VIS-15. Colours on the page resolve to the declared palette and roles.** Class: convention.
- Bad: 31 distinct text colours on one page (damn.academy); greys that differ by 1–2 ΔE from each other; an off-palette blue in one card.
- Good: Material 3 colour roles or Carbon tokens; Refactoring UI's palette of greys plus primary plus accents, each with predefined shades; Linear's theme generated from a few LCH variables.
- Verify: Playwright collects computed `color`, `background-color`, `border-color`, `fill`, `stroke`; convert to OKLab and match to the nearest token from `style.tokens`; report colours with ΔE(OK) > 0.02 from every token and the count of distinct colours after merging within 0.02. Screenshot pass: quantise the first viewport to 16 colours in OKLab and report the area share of each palette role.

**S-VIS-16. One accent, used sparingly and for meaning.** Class: convention.
- Bad: the accent colour fills section backgrounds, decorative icons and the primary button, so the button no longer stands out.
- Good: accent reserved for primary actions, links and current state (Material "primary", GOV.UK green start button); the 60-30-10 split as a rough guide (Itten's contrast of extension).
- Verify: from the screenshot, area share of the accent role in the first viewport; signal above 15%. From the DOM, list element types that use the accent background; signal when non-interactive elements use it, unless declared.

**S-VIS-17. Icons and imagery are one family.** Class: convention for icons, judgement for imagery.
- Bad: outline icons with 1.5 px stroke next to filled icons with 2 px stroke; icons at 14, 16, 18 and 20 px in one toolbar; flat illustrations mixed with stock photos and 3D renders.
- Good: Carbon icon sizes 16/20/24/32 with consistent stroke; SF Symbols matched to text weight; one illustration style named in the style tile.
- Verify: inline `svg` and icon fonts: distinct rendered sizes per toolbar or list (signal > 1), distinct `stroke-width` values and fill vs stroke usage (signal > 1 style per page); icon size equals the adjacent text's line height or a declared icon size. Imagery style goes to the VLM rubric with the style tile as reference.

### Composition and harmony (conventions and judgement)

**S-VIS-21. Proportions come from a declared set.** Class: convention.
- Bad: media boxes at 1.43, 1.52, 1.61 and 1.77 on one page; cards of the same kind with different heights in one row.
- Good: a small set of aspect ratios (1:1, 4:3, 3:2, 16:9) and a modular type ratio; the golden ratio is one allowed choice, not a requirement (Green 1995; McManus et al. 2010).
- Verify: collect width/height ratios of images, videos and cards; cluster with 3% tolerance; signal when a page uses more than 3 clusters or a ratio outside the declared set; signal when siblings of the same component in one row differ in height by > 4 px (unless the row is a masonry layout declared as such).

**S-VIS-22. The palette is harmonious by construction.** Class: convention.
- Bad: shades built in HSL so that "blue-500" and "yellow-500" have very different perceived lightness; a secondary colour picked by eye with no relation to the primary.
- Good: palette built in OKLCH with even lightness steps across hues (Stripe's colour-system method, Evil Martians on OKLCH); scheme declared in the tokens file (analogous plus one complementary accent is the evidence-friendly default, Schloss & Palmer 2011).
- Verify: static check over the tokens file: for each shade step, the OKLCH lightness of all hues lies within 0.05 of each other; text/background role pairs meet WCAG contrast (S-GUI-4); the declared scheme's hue angles are within 15° of the computed hues. Runtime: S-VIS-15.

**S-VIS-23. The reading path leads to the primary action.** Class: judgement with a measured proxy.
- Bad: the primary button sits below a large illustration at 1280 px and is out of the first viewport at 360 px.
- Good: headline → lead → primary action in reading order, all in the first viewport at 360 px and 1280 px, as in GOV.UK start pages.
- Verify: Playwright: the primary action (first accent-role button, or `data-primary`) is within the first viewport at the phone and desktop widths and follows the `h1` in DOM and visual order. The VLM rubric comments on the path.

### Style consistency and currency

**S-VIS-24. The project has a machine-readable style spec.** Class: convention for presence, defect for internal contradictions.
- Bad: no tokens file; the "palette" exists only in a Figma file; the CSS defines 14 greys.
- Good: DTCG tokens file built by Style Dictionary into CSS variables; a style tile image; a `deviations` list (format above).
- Verify: the site check refuses convention checks with a note "no style spec" and runs defaults; static check that the tokens file parses, that the CSS custom properties generated from it exist in the built CSS, and that every declared deviation's selector matches at least one element on at least one route (stale deviations are reported).

**S-VIS-25. Deviations are declared; undeclared ones are reported.** Class: process rule.
- Bad: an agent adds `margin-left: -37px` to make a headline "pop", and the next agent copies it to three other pages.
- Good: the hang is declared once with a reason; other pages either use the same declared class or follow the grid.
- Verify: each convention check excludes elements matching declared deviations for that rule and lists them under `declared` in `web-result.json`; everything else under `signals`. A PR that adds a deviation shows it in the acceptance report, where the owner sees it once.

**S-VIS-26. The visual style is current for its kind of site, judged against references.** Class: judgement; labelled taste.
- Bad: a 2026 developer-tool landing page with a stock-photo hero of people at a whiteboard and long-shadow icons.
- Good: references chosen per site type and frozen as screenshots in the style spec (for example Linear and Vercel for developer tools, GOV.UK for documentation and forms, Stripe for product marketing); era markers listed in the rubric with dates.
- Verify: the VLM rubric (S-VIS-27) adds an "era markers" checklist: the model names any marker it sees with a bounding box and the period it associates with it; reported as taste, never a gate.

### The art-director rubric (judgement)

**S-VIS-27. The art-director judgement is pairwise, repeated, anchored and about the result.** Class: judgement, advisory.
- Bad: one prompt "rate this design 1–10" on one screenshot, one run, one model; a score that rewards compliance with the S-VIS conventions and penalises a deliberate Swiss-style asymmetric layout that is better.
- Good: the procedure below, built from Zheng et al. 2023, Shi et al. 2024, Prometheus and UICrit.
- Verify (procedure):
  1. Inputs per route: first-viewport and full-page screenshots at 360 and 1280 px, the style tile, 2–3 frozen reference screenshots of the same site type, and the previous version's screenshots when the PR changes the route.
  2. Axes (from VisAWI and the composition sources): hierarchy and focal point; composition and balance; typography; colour; imagery and icons; craftsmanship (alignment, spacing, finish); fit to its kind of site (prototypicality); currency (taste). Each axis has an anchored 1–5 scale with one sentence per level and one reference image per level 1, 3 and 5 (UICrit-style few-shot with marked regions).
  3. Mode: pairwise "which is better on this axis, A or B, and why, citing regions" against each reference and against the previous version; each pair run in both orders; disagreement between orders counts as a tie (Zheng et al.).
  4. Repeats: three runs per order per model, two model families; a verdict counts when the majority agrees; report agreement as a number.
  5. Instruction: "Judge the result, not compliance with grid, scale or proportion rules. A layout that breaks a convention on purpose and works better should win." Deterministic check results are not given to the judge, so it cannot score compliance.
  6. Output: per axis the pairwise outcomes and reasons with bounding boxes; findings with boxes that appear in ≥ 2 of 3 runs become suggested items for the PR comment; findings confirmed by a human and expressible as a measurement become deterministic tests.
  7. Calibration: once per quarter a human designer judges the same pairs; record agreement per axis and drop axes where the model agrees with the designer less than chance plus a margin.

**S-VIS-28. A VLM finding without a region and reproduction is not reported.** Class: process rule.
- Bad: "the spacing feels inconsistent" with no location; a finding that appears in one run of six.
- Good: "card row in section 'Use cases', 860–940 px: gaps 24/24/22 px", with a box, seen in 4 of 6 runs; then S-VIS-9 measures it.
- Verify: the rubric runner drops findings without a bounding box and findings below the reproduction threshold; the PR comment links each finding to the deterministic rule that could confirm it, if any.

### CSS craft

**S-VIS-29. Stylelint enforces tokens and modern layout.** Class: defect for new violations in changed files, convention for existing ones.
- Bad: `margin-top: 13px !important`, `color: #3a3f47`, `z-index: 9999`, `#header .nav > ul li a` selectors, `margin-left` in a site with Russian and future right-to-left locales.
- Good: values through CSS variables from tokens; logical properties (`margin-inline-start`, `padding-block`); low-specificity class selectors; z-index from a token scale.
- Verify: Stylelint config in the kit: `declaration-no-important: true`; `selector-max-id: 0`; `selector-max-specificity: "0,3,0"`; `color-no-hex: true` and `color-named: "never"` outside the tokens file; plugin `stylelint-declaration-strict-value` (`scale-unlimited/declaration-strict-value`) for `/color$/`, `font-size`, `font-weight`, `z-index`, `/^(margin|padding|gap|row-gap|column-gap)/` with `ignoreValues: [0, auto, inherit, "1px"]`; plugin `stylelint-use-logical` (`csstools/use-logical: "always"`); `number-max-precision: 3`; `unit-allowed-list` without `pt`, `cm`; `declaration-property-value-disallowed-list` for `float: [left, right]` outside prose images. Runs on changed CSS in CI; the full report goes into signals.

**S-VIS-30. Layout uses flow, flex and grid; absolute positioning only for overlays.** Class: convention.
- Bad: a card grid built with `position: absolute; top: 412px`; a heading nudged with `transform: translateY(-3px)` or `margin-top: -37px` (magic numbers); media queries at 1023 px to patch one element.
- Good: grid and flex with `gap`; component breakpoints by container queries (`@container`, CSS Containment Level 3, https://www.w3.org/TR/css-contain-3/); intrinsic sizing with `minmax()` and `clamp()`.
- Verify: Playwright counts visible elements with `position: absolute|fixed` that contain text and are not inside a `dialog`, `[role=menu]`, `[role=tooltip]`, `[popover]` or a declared overlay; reports negative margins and translate transforms on text elements; Stylelint `declaration-property-value-disallowed-list` reports negative margin literals outside declared classes. Signals only, since some absolute positioning is legitimate.

### Implementation notes for `runners/web`

- New module `src/visual.ts` beside `src/checks.ts`; test titles `S-VIS-<n> <check> <route> [<viewport>]` like the existing `U-xx` tests; results in `web-result.json` split into `failures` (defects), `signals`, `declared` and `ignored`.
- New `checks` keys: `layoutDefects` (S-VIS-1 to 7, on by default), `conventions` (S-VIS-8 to 22, on by default, never failing), `sweep: {from: 320, to: 1440, step: 40}`, `artDirector` (off by default; runs only in a separate workflow with model credentials).
- Measurement lessons from the probe: count wrapped lines and overlaps from text-node `getClientRects()`, not element boxes; ignore SVG icons when counting lines; round font sizes to 0.5 px and cluster colours in OKLab before counting; give fluid `clamp()` values a tolerance.
- Static checks (S-VIS-22, S-VIS-24, S-VIS-29) run before the browser in the same job as the existing Stylelint and contrast gates (S-SUITE-4 in note 03).
- All browser runs stay in CI or a pod on the workshop cluster (S-SUITE-7).

---

## Gaps and disagreements

1. **8-pt vs any scale.** Material and Carbon use 4/8; GOV.UK uses 5. Recommendation: rule on "one declared scale"; 4/8 only as the default.
2. **Measure: 75 or 90 characters.** Bringhurst 45–75 for print; Butterick 45–90 for the web; Refactoring UI 45–75. Recommendation: signal outside 45–75, "likely defect" above 90.
3. **Golden ratio, rule of thirds, 60-30-10, Z pattern.** Popular in design writing, weak or no empirical support (Green 1995; McManus et al. 2010; Amirshahi et al. 2014; NN/g on F-pattern). Recommendation: allowed as declared choices and rubric vocabulary, never measured against.
4. **Aesthetics vs usability.** Tractinsky 2000 says beauty raises perceived usability; Tuch et al. 2012 show bad usability lowers perceived beauty. Recommendation: visual-quality checks sit beside, not instead of, the usability and accessibility gates of note 03.
5. **Universal vs local taste.** Reinecke & Gajos 2014 show preferred complexity and colourfulness vary by country, age and education. Recommendation: thresholds for complexity are relative to the site's own baseline and its chosen references, not global.
6. **Tufte vs embellishment.** Bateman et al. 2010 found embellished charts better remembered without accuracy loss. Recommendation: data-graphic rules only for dashboards and documentation charts; marketing charts declare their style.
7. **General VLMs as judges.** UIClip reports large general VLMs perform poorly at ranking UI quality; UICrit shows few-shot anchors raise LLM critique quality but not to designer level; Duan et al. 2024 report useful but error-prone feedback. Recommendation: advisory only, pairwise, repeated, region-anchored, calibrated against a human designer.
8. **Consistency vs expressiveness.** Design systems push consistency; Carson, Sagmeister and Samara show expressive breaks that work. Carbon resolves it with two registers. Recommendation: consistency is checked within a register; expressive pages are declared in the style spec.
9. **Baseline grid on the web.** Strict baseline alignment was impractical before `text-box-trim`; browser support is still uneven. Recommendation: measure rhythm in multiples of a unit, do not require baseline alignment.

## Unverified

- Exact metric list and variance figures of Miniukovich & De Angeli CHI 2015 (abstract says eight metrics; secondary sources list six).
- AIM's current metric count and whether the hosted service is maintained; the code repository was not inspected.
- UIClip's reported numbers for general VLMs (stated from the paper's summary, not the tables).
- Amirshahi et al. 2014 conclusion on the rule of thirds (from memory of the abstract).
- Stable status and date of the W3C DTCG token format; `text-box-trim` support in Firefox.
- Era-marker dates in G are approximate and are taste.
- Field observations are from one desktop Chrome session (1470 px window, macOS fonts, same-origin iframe for widths); character counts use the width of "0", which overstates characters per line for proportional fonts by roughly 10–20%; CI numbers may differ slightly. Overlap, occlusion (S-VIS-3), icon and colour-area checks were not run on the sites.
