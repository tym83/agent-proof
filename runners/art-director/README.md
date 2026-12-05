# Art-director judgement

The art director is an advisory judgement of how well a page is designed (rule V-22 of [principle 9](../../principles/09-visual-design.md)). It gives a second opinion on what measurements cannot decide: whether the page has a clear focal point, whether its composition holds together, whether it looks current for its kind of site. It never fails a check.

General vision models are weak at ranking interface quality and tend to prefer whichever image they see first. A single "rate this page from 1 to 10" prompt is therefore noise. The runner follows the procedure from research on model judges instead:

- **Pairwise against references.** The page is compared with screenshots of recognised products of the same site type, listed in [references.yaml](references.yaml). The judge says which image is better on each axis, not how good one image is.
- **Both orders.** Each pair is judged once with the page as image A and once as image B. When the two orders disagree on an axis, the run counts as a tie on that axis.
- **Several runs.** Each order runs three times by default. An axis gets the verdict a majority of runs gives, or `split`. With several `--model` values the summary keeps only verdicts all models agree on.
- **An anchored rubric.** [rubric.md](rubric.md) describes scores 1, 3 and 5 for each of eight axes: hierarchy, composition, typography, colour, imagery, craftsmanship, fit to its kind of site, and currency, which is labelled as taste.
- **Regions and reproduction.** A finding must mark a region of the image and appear in at least two thirds of the runs; other findings are dropped and counted.
- **No compliance score.** The judge gets the two images, the rubric and the site type, never the results of the deterministic checks. Its instructions say that a design that breaks a convention on purpose and works better should win.

## Running it

Take the screenshots with the site kit (`npm ci` in `runners/web` first), then run the judgement anywhere `claude` is logged in; `run.sh` needs only `node` and `jq` besides it:

```bash
cd runners/web
node src/capture.mjs --out ../../shots --url https://example.com/ --name example-home
node src/capture.mjs --out ../../refs --references ../art-director/references.yaml
cd ../..
runners/art-director/run.sh --subject shots/example-home-1280.png --name "example.com home" \
  --site-type devtool --reference-dir refs --runs 3 --max-budget-usd 0.5 --out art-director-runs
```

`run.sh` takes the references from `captured.json` in the reference directory, which `capture.mjs` writes with each product's metadata and the time of the picture. It uses every captured reference of the site type at the subject's width, or only those named with `--reference`.

Each call runs in `art-director-runs/<reference>/<model>/run-<n>/<order>/` with the two images, `meta.json`, the raw answer of `claude` and `verdict.json`. `claude -p` runs with the [art-director agent](../../plugin/agents/art-director.md) as its only agent and the Read tool as its only tool; settings files and MCP servers are switched off. `--max-budget-usd` caps the cost of each call.

`aggregate.mjs` then writes `art-director-report.json`, valid against [schemas/art-director-report.v1.json](../../schemas/art-director-report.v1.json), and prints the summary. `run.sh` exits 0 when the report is written, 2 on a usage error and 3 when a call produced no verdict; the report is written in that case too and lists the missing calls.

## References

`references.yaml` keeps only metadata: the product, the URL, the site types it serves as a reference for, the date it was chosen and why. The screenshots are not committed, because the sites' terms do not say that their pages may be redistributed. A project that wants a fixed reference set keeps the captured directory, whose `captured.json` records when each picture was taken, next to its style spec. The owner's own sites are test subjects, never references. A reference must be a product of the same kind that the site's own readers know and would compare it with: for a DevOps training site that is KodeKloud or Killercoda, not a government portal. `capture.mjs` removes cookie banners from the page before the screenshot, without answering them, so the judge compares the design and not the banner. A site that answers an automated browser with a bot check, as Codecademy does, cannot be a reference.

## Testing the runner

`test/aggregate.test.mjs` tests the aggregation rules with `node --test`: orders that disagree become a tie, the majority of runs decides, models that disagree leave the summary open, and findings without a box or a majority are dropped. `test/run-test.sh` runs `run.sh` with the stub in `test/stub/claude`, which prefers image A on one axis to simulate position bias. It checks that every reference is judged in both orders in every run, that the bias becomes a tie, that the prompt carries the rubric and the rule-breaking instruction but no check result, and the exit codes. Neither test runs a real model.
