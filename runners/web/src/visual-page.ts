// The in-page half of the visual design checks (principle 9). installVisualLib
// runs inside the browser through page.evaluate and defines window.__apv, a
// set of measurements over the rendered page: text-node line boxes, computed
// styles and bounding boxes. Everything the measurements need is defined
// inside the function, because Playwright sends only its source text.
//
// Two lessons from the field probe shape the code: overlap and wrapping are
// counted from the per-line rects of text nodes (Range.getClientRects), never
// from element boxes, because a wrapped inline element's box spans both
// lines; and icons (SVG) are not text, so an icon on its own line box does not
// make a button "wrap".

export interface PageDeviation {
  selector: string;
  rule: string;
}

// An item of a check, before the Node side adds the rule and the reason.
// key is stable across widths, so the sweep can merge the same problem.
export interface PageItem {
  key: string;
  message: string;
  selector?: string;
  dev?: number;
}

export interface PageResult {
  items: PageItem[];
  declared: PageItem[];
  notes: string[];
}

export interface StyleArgs {
  spacingScale: number[] | null;
  typeScale: number[] | null;
  maxSizes: number;
  maxWeights: number;
  maxFamilies: number;
  measure: { min: number; max: number; hardMax: number };
  grid: { columns: number; maxWidth: number; gutter: number; margin: number } | null;
  colors: string[];
  accent: string | null;
  maxColors: number;
  proportions: number[] | null;
}

export interface Shift {
  value: number;
  time: number;
  sources: string[];
}

// recordShifts is an init script: it collects layout-shift entries from the
// first paint on, before any script of the page runs (V-06).
export function recordShifts(): void {
  const w = window as unknown as { __apShifts: Shift[] };
  w.__apShifts = [];
  const name = (n: Node | null): string => {
    if (!n || !(n instanceof Element)) return '(text)';
    const cls = typeof n.className === 'string' && n.className.trim() ? '.' + n.className.trim().split(/\s+/).slice(0, 2).join('.') : '';
    return n.tagName.toLowerCase() + (n.id ? '#' + n.id : '') + cls;
  };
  try {
    new PerformanceObserver((list) => {
      for (const e of list.getEntries() as unknown as { value: number; startTime: number; hadRecentInput: boolean; sources?: { node: Node | null }[] }[]) {
        if (e.hadRecentInput) continue;
        w.__apShifts.push({ value: e.value, time: e.startTime, sources: (e.sources ?? []).map((s) => name(s.node)) });
      }
    }).observe({ type: 'layout-shift', buffered: true });
  } catch {
    // Not supported: the V-06 test reports that it could not measure.
  }
}

export function installVisualLib(deviations: PageDeviation[]): void {
  type Box = { left: number; top: number; right: number; bottom: number; width: number; height: number };
  type Out = PageResult;

  const SKIP = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT', 'TEMPLATE', 'HEAD', 'TITLE', 'META', 'LINK', 'svg', 'SVG']);
  const visCache = new Map<Element, boolean>();
  const reset = () => visCache.clear();

  const visible = (el: Element): boolean => {
    let v = visCache.get(el);
    if (v === undefined) {
      v = el.checkVisibility({ checkOpacity: true, checkVisibilityCSS: true });
      if (v) {
        const r = el.getBoundingClientRect();
        v = r.width > 0 && r.height > 0;
      }
      visCache.set(el, v);
    }
    return v;
  };

  const one = (e: Element): string => {
    const tag = e.tagName.toLowerCase();
    if (e.id) return `${tag}#${CSS.escape(e.id)}`;
    const cls = typeof e.className === 'string' ? e.className.trim().split(/\s+/).filter(Boolean).slice(0, 2) : [];
    return tag + cls.map((c) => '.' + CSS.escape(c)).join('');
  };
  const desc = (el: Element): string => {
    const parts: string[] = [];
    let e: Element | null = el;
    for (let i = 0; i < 3 && e && e !== document.body && e !== document.documentElement; i++) {
      parts.unshift(one(e));
      if (e.id) break;
      e = e.parentElement;
    }
    return parts.join(' > ') || el.tagName.toLowerCase();
  };
  const snip = (s: string | null | undefined, n = 40): string => {
    const t = (s ?? '').replace(/\s+/g, ' ').trim();
    return t.length > n ? t.slice(0, n - 1) + '…' : t;
  };
  const textOf = (el: Element) => snip((el as HTMLElement).innerText ?? el.textContent);
  const px = (v: string) => {
    const n = parseFloat(v);
    return Number.isFinite(n) ? n : 0;
  };
  const r1 = (n: number) => Math.round(n * 10) / 10;
  const half = (n: number) => Math.round(n * 2) / 2;
  const vw = () => document.documentElement.clientWidth;
  const vh = () => window.innerHeight;

  const devFor = (el: Element, rule: string): number => {
    for (let i = 0; i < deviations.length; i++) {
      const d = deviations[i];
      if (d.rule !== rule) continue;
      try {
        if (el.closest(d.selector)) return i;
      } catch {
        // An invalid selector matches nothing; the V-21 style test reports it.
      }
    }
    return -1;
  };
  const newOut = (): Out => ({ items: [], declared: [], notes: [] });
  // emit records an item, or a declared item when a deviation covers el.
  const emit = (o: Out, rule: string, el: Element | null, key: string, message: string) => {
    const dev = el ? devFor(el, rule) : -1;
    const item: PageItem = { key, message, selector: el ? desc(el) : undefined };
    if (dev >= 0) o.declared.push({ ...item, dev });
    else o.items.push(item);
  };

  const allElements = (limit = 6000): Element[] => {
    const out: Element[] = [];
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_ELEMENT, {
      acceptNode: (n) => (SKIP.has((n as Element).tagName) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT),
    });
    for (let n = walk.nextNode(); n && out.length < limit; n = walk.nextNode()) {
      if (visible(n as Element)) out.push(n as Element);
    }
    return out;
  };

  const textNodes = (root: Element = document.body, limit = 5000): Text[] => {
    const out: Text[] = [];
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode: (n) => {
        const p = n.parentElement;
        if (!p || !n.nodeValue || !n.nodeValue.trim()) return NodeFilter.FILTER_REJECT;
        if (SKIP.has(p.tagName) || p.closest('svg')) return NodeFilter.FILTER_REJECT;
        return visible(p) ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT;
      },
    });
    for (let n = walk.nextNode(); n && out.length < limit; n = walk.nextNode()) out.push(n as Text);
    return out;
  };

  const rectsOf = (node: Node): Box[] => {
    const range = document.createRange();
    range.selectNodeContents(node);
    return Array.from(range.getClientRects())
      .filter((r) => r.width >= 1 && r.height >= 2)
      .map((r) => ({ left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height }));
  };

  // lines groups rects into line boxes: two rects are on one line when they
  // overlap vertically by more than half of the smaller height.
  const lines = (rects: Box[]): Box[][] => {
    const sorted = [...rects].sort((a, b) => a.top - b.top || a.left - b.left);
    const out: Box[][] = [];
    for (const r of sorted) {
      const line = out.find((l) => {
        const top = Math.min(...l.map((x) => x.top));
        const bottom = Math.max(...l.map((x) => x.bottom));
        const ov = Math.min(bottom, r.bottom) - Math.max(top, r.top);
        return ov > Math.min(r.height, bottom - top) / 2;
      });
      if (line) line.push(r);
      else out.push([r]);
    }
    return out;
  };

  const clipCache = new Map<Element, Box | null>();
  // clipBox is the visible area an element's content can show in: the
  // intersection of the client boxes of its ancestors that clip overflow.
  const clipBox = (el: Element): Box | null => {
    if (clipCache.has(el)) return clipCache.get(el) ?? null;
    let box: Box | null = null;
    const parent = el.parentElement;
    if (parent && parent !== document.documentElement) box = clipBox(parent);
    const cs = getComputedStyle(el);
    const clips = (v: string) => v === 'hidden' || v === 'clip' || v === 'auto' || v === 'scroll';
    if (el !== document.body && (clips(cs.overflowX) || clips(cs.overflowY))) {
      const r = el.getBoundingClientRect();
      const own: Box = {
        left: clips(cs.overflowX) ? r.left + el.clientLeft : -1e9,
        right: clips(cs.overflowX) ? r.left + el.clientLeft + el.clientWidth : 1e9,
        top: clips(cs.overflowY) ? r.top + el.clientTop : -1e9,
        bottom: clips(cs.overflowY) ? r.top + el.clientTop + el.clientHeight : 1e9,
        width: 0,
        height: 0,
      };
      box = box ? intersect(box, own) : own;
    }
    clipCache.set(el, box);
    return box;
  };
  const intersect = (a: Box, b: Box): Box => {
    const left = Math.max(a.left, b.left);
    const top = Math.max(a.top, b.top);
    const right = Math.min(a.right, b.right);
    const bottom = Math.min(a.bottom, b.bottom);
    return { left, top, right, bottom, width: Math.max(0, right - left), height: Math.max(0, bottom - top) };
  };

  // ---------- colour ----------
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = 1;
  const ctx = canvas.getContext('2d', { willReadFrequently: true });
  const rgbCache = new Map<string, number[] | null>();
  // rgba resolves any CSS colour (rgb, lab, oklch, color()) to sRGB bytes by
  // painting it, since computed styles may keep modern colour spaces.
  const rgba = (css: string): number[] | null => {
    if (rgbCache.has(css)) return rgbCache.get(css) ?? null;
    let out: number[] | null = null;
    if (ctx && css && css !== 'none' && css !== 'transparent') {
      ctx.clearRect(0, 0, 1, 1);
      ctx.fillStyle = '#000';
      ctx.fillStyle = css;
      ctx.fillRect(0, 0, 1, 1);
      const d = ctx.getImageData(0, 0, 1, 1).data;
      out = [d[0], d[1], d[2], d[3] / 255];
    }
    rgbCache.set(css, out);
    return out;
  };
  const hex = (c: number[]) => '#' + c.slice(0, 3).map((v) => v.toString(16).padStart(2, '0')).join('');
  const oklab = (c: number[]): number[] => {
    const lin = (v: number) => {
      const x = v / 255;
      return x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
    };
    const [r, g, b] = [lin(c[0]), lin(c[1]), lin(c[2])];
    const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
    const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
    const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
    return [
      0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
      1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
      0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s,
    ];
  };
  const dE = (a: number[], b: number[]) => Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
  const chroma = (lab: number[]) => Math.hypot(lab[1], lab[2]);
  const bgOf = (el: Element): number[] | null => {
    const c = rgba(getComputedStyle(el).backgroundColor);
    return c && c[3] > 0.5 ? c : null;
  };

  const INTERACTIVE = 'a[href], button, input:not([type=hidden]), select, textarea, summary, [role=button], [role=link], [role=tab], [role=menuitem]';
  const isInteractive = (el: Element) => el.matches(INTERACTIVE);

  // accentColor is the declared accent, or the most frequent strongly
  // coloured background among buttons and links.
  const accentColor = (declared: string | null): number[] | null => {
    if (declared) return rgba(declared);
    const counts = new Map<string, { c: number[]; n: number }>();
    for (const el of Array.from(document.querySelectorAll(INTERACTIVE))) {
      if (!visible(el)) continue;
      const c = bgOf(el);
      if (!c || chroma(oklab(c)) < 0.06) continue;
      const k = hex(c);
      const e = counts.get(k) ?? { c, n: 0 };
      e.n++;
      counts.set(k, e);
    }
    let best: { c: number[]; n: number } | null = null;
    for (const e of counts.values()) if (!best || e.n > best.n) best = e;
    return best ? best.c : null;
  };
  const isAccent = (el: Element, accent: number[]) => {
    const c = bgOf(el);
    return !!c && dE(oklab(c), oklab(accent)) < 0.04;
  };

  // ---------- defects ----------

  // V-04: the page scrolls sideways.
  const overflow = (): Out => {
    const o = newOut();
    const de = document.documentElement;
    if (de.scrollWidth > de.clientWidth) {
      const wide = allElements()
        .map((el) => ({ el, right: el.getBoundingClientRect().right }))
        .filter((x) => x.right > de.clientWidth + 1)
        .sort((a, b) => b.right - a.right)
        .slice(0, 3)
        .map((x) => desc(x.el));
      o.items.push({ key: 'overflow ' + wide.join(','), message: `horizontal scroll${wide.length ? '; widest: ' + wide.join('; ') : ''}` });
    }
    return o;
  };

  // V-01: text overlaps text or a control.
  const overlap = (): Out => {
    const o = newOut();
    type It = Box & { el: Element; text: boolean };
    const items: It[] = [];
    const W = vw();
    const add = (el: Element, r: Box, text: boolean) => {
      const clip = clipBox(el);
      const b = clip ? intersect(r, clip) : r;
      if (b.width < 2 || b.height < 2 || b.right <= 0 || b.left >= W) return;
      items.push({ ...b, el, text });
    };
    // Fixed and sticky layers (headers, consent banners, chat buttons) lie
    // over the page by design; V-03 checks what they cover.
    const layered = new Map<Element, boolean>();
    const inLayer = (el: Element | null): boolean => {
      if (!el || el === document.body) return false;
      const known = layered.get(el);
      if (known !== undefined) return known;
      const pos = getComputedStyle(el).position;
      const v = pos === 'fixed' || pos === 'sticky' || inLayer(el.parentElement);
      layered.set(el, v);
      return v;
    };
    for (const t of textNodes()) {
      const p = t.parentElement as Element;
      if (p.closest('[data-overlay]') || inLayer(p)) continue;
      for (const r of rectsOf(t)) add(p, r, true);
    }
    for (const el of Array.from(document.querySelectorAll('a[href], button, input:not([type=hidden]), select, textarea'))) {
      if (!visible(el) || el.closest('[data-overlay]') || inLayer(el)) continue;
      for (const r of Array.from(el.getClientRects())) {
        add(el, { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height }, false);
      }
    }
    items.sort((a, b) => a.top - b.top);
    const seen = new Set<string>();
    for (let i = 0; i < items.length; i++) {
      const a = items[i];
      for (let j = i + 1; j < items.length && items[j].top < a.bottom; j++) {
        const b = items[j];
        if (!a.text && !b.text) continue;
        if (a.el === b.el || a.el.contains(b.el) || b.el.contains(a.el)) continue;
        const ox = Math.min(a.right, b.right) - Math.max(a.left, b.left);
        const oy = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
        if (ox <= 2 || oy <= Math.max(2, 0.3 * Math.min(a.height, b.height))) continue;
        // A floating label drawn inside its own field is not an overlap.
        const label = (x: It, y: It) => x.el.closest('label') && (x.el.closest('label') as HTMLLabelElement).control === y.el;
        if (label(a, b) || label(b, a)) continue;
        const ka = desc(a.el);
        const kb = desc(b.el);
        const key = ka < kb ? `${ka}|${kb}` : `${kb}|${ka}`;
        if (seen.has(key)) continue;
        seen.add(key);
        const what = (x: It) => `${x.text ? 'text' : 'control'} "${textOf(x.el)}" (${desc(x.el)})`;
        o.items.push({ key: 'overlap ' + key, message: `${what(a)} overlaps ${what(b)}`, selector: ka });
      }
    }
    return o;
  };

  // V-02: content is cut off by a container, or truncated with no way to read it.
  const clipped = (): Out => {
    const o = newOut();
    for (const el of allElements()) {
      const r = el.getBoundingClientRect();
      if (r.width < 4 || r.height < 4) continue;
      const cs = getComputedStyle(el);
      const hidden = (v: string) => v === 'hidden' || v === 'clip';
      const cx = hidden(cs.overflowX);
      const cy = hidden(cs.overflowY);
      const clamp = cs.getPropertyValue('-webkit-line-clamp');
      const ellipsis = cs.textOverflow === 'ellipsis' && cx && el.scrollWidth > el.clientWidth + 1;
      const clamped = clamp && clamp !== 'none' && el.scrollHeight > el.clientHeight + 1;
      if (ellipsis || clamped) {
        const he = el as HTMLElement;
        const full = he.title || el.getAttribute('aria-label') || el.closest('details');
        if (el.closest('[data-truncate]') && full) continue;
        o.items.push({
          key: 'truncated ' + desc(el),
          message: `text "${textOf(el)}" in ${desc(el)} is truncated with ${ellipsis ? 'an ellipsis' : 'a line clamp'}; mark it data-truncate and give the full text in title or aria-label`,
          selector: desc(el),
        });
        continue;
      }
      if (!(cx && el.scrollWidth > el.clientWidth + 1) && !(cy && el.scrollHeight > el.clientHeight + 1)) continue;
      if (el === document.body || el.closest('[data-truncate]')) continue;
      const box = {
        left: r.left + el.clientLeft,
        top: r.top + el.clientTop,
        right: r.left + el.clientLeft + el.clientWidth,
        bottom: r.top + el.clientTop + el.clientHeight,
      };
      let cut: Text | null = null;
      for (const t of textNodes(el, 400)) {
        for (const tr of rectsOf(t)) {
          const inside = tr.right > box.left && tr.left < box.right && tr.bottom > box.top && tr.top < box.bottom;
          const beyond =
            (cx && (tr.left < box.left - 2 || tr.right > box.right + 2)) || (cy && (tr.top < box.top - 2 || tr.bottom > box.bottom + 2));
          // Text wholly outside (an off-screen slide) is hidden on purpose;
          // text that crosses the edge is cut.
          if (inside && beyond) cut = t;
        }
        if (cut) break;
      }
      if (cut) {
        o.items.push({
          key: 'clipped ' + desc(el),
          message: `text "${snip(cut.nodeValue)}" is cut off by ${desc(el)} (overflow ${cs.overflowX}/${cs.overflowY})`,
          selector: desc(el),
        });
      }
    }
    return o;
  };

  const LABELLED = /(^|[-_])(btn|button|chip|badge|pill|tag|cta)($|[-_])/i;
  // V-05: a button or short label wraps onto more than one line.
  const wraps = (): Out => {
    const o = newOut();
    const candidates = Array.from(document.querySelectorAll('button, [role=button], [role=tab], label, a, span, div')).filter((el) => {
      if (!visible(el)) return false;
      if (el.matches('button, [role=button], [role=tab], label')) return true;
      const cls = typeof el.className === 'string' ? el.className.split(/\s+/) : [];
      return cls.some((c) => LABELLED.test(c));
    });
    const set = new Set(candidates);
    for (const el of candidates) {
      if (el.closest('[data-multiline]')) continue;
      // A container of buttons is not a button.
      if (Array.from(el.querySelectorAll('*')).some((d) => set.has(d))) continue;
      const text = ((el as HTMLElement).innerText ?? '').replace(/\s+/g, ' ').trim();
      if (text.length === 0 || text.length > 40) continue;
      const rects = textNodes(el, 50).flatMap(rectsOf);
      if (lines(rects).length > 1) {
        o.items.push({ key: 'wrap ' + desc(el), message: `"${snip(text)}" in ${desc(el)} wraps onto ${lines(rects).length} lines`, selector: desc(el) });
      }
    }
    return o;
  };

  // V-13 (signal): a heading of three or more words leaves one word alone on its last line.
  const orphans = (): Out => {
    const o = newOut();
    for (const h of Array.from(document.querySelectorAll('h1, h2, h3'))) {
      if (!visible(h)) continue;
      const words: Box[] = [];
      let lastWord = '';
      for (const t of textNodes(h, 50)) {
        const s = t.nodeValue ?? '';
        for (const m of s.matchAll(/\S+/g)) {
          const range = document.createRange();
          range.setStart(t, m.index ?? 0);
          range.setEnd(t, (m.index ?? 0) + m[0].length);
          const rr = range.getClientRects()[0];
          if (rr && rr.width > 0) {
            words.push({ left: rr.left, top: rr.top, right: rr.right, bottom: rr.bottom, width: rr.width, height: rr.height });
            lastWord = m[0];
          }
        }
      }
      if (words.length < 3) continue;
      const ls = lines(words);
      if (ls.length >= 2 && ls[ls.length - 1].length === 1) {
        const full = (h.textContent ?? '').replace(/\s+/g, ' ').trim();
        // Headings that share a selector (a list of post titles) are told apart by their text.
        emit(o, 'V-13', h, 'orphan ' + desc(h) + ' ' + full.slice(0, 80), `${h.tagName.toLowerCase()} "${textOf(h)}" leaves "${lastWord}" alone on its last line; use text-wrap: balance`);
      }
    }
    return o;
  };

  const scrollTop = () => window.scrollTo({ top: 0, left: 0, behavior: 'instant' });

  // V-03: something covers an interactive element or the target of an in-page link.
  // shownPart is the part of an element's box that its scrolling and clipping
  // ancestors let through: the label of a link in a collapsed sidebar goes on
  // under the page, out of sight, and the link is still not covered.
  const shownPart = (el: Element) => {
    const r = el.getBoundingClientRect();
    const box = { left: r.left, top: r.top, right: r.right, bottom: r.bottom };
    let position = getComputedStyle(el).position;
    for (let a = el.parentElement; a && a !== document.body && a !== document.documentElement && position !== 'fixed'; a = a.parentElement) {
      const cs = getComputedStyle(a);
      // A box with position: absolute is clipped by its positioned ancestors only.
      if (position === 'absolute' && cs.position === 'static') continue;
      position = cs.position;
      const c = a.getBoundingClientRect();
      if (cs.overflowX !== 'visible') {
        box.left = Math.max(box.left, c.left);
        box.right = Math.min(box.right, c.right);
      }
      if (cs.overflowY !== 'visible') {
        box.top = Math.max(box.top, c.top);
        box.bottom = Math.min(box.bottom, c.bottom);
      }
    }
    return box;
  };

  const covered = (): Out => {
    const o = newOut();
    const els = Array.from(document.querySelectorAll(INTERACTIVE + ', [tabindex]:not([tabindex="-1"])'))
      .filter((el) => visible(el) && !el.closest('[data-overlay]') && getComputedStyle(el).pointerEvents !== 'none')
      .slice(0, 400);
    const seen = new Set<string>();
    for (const el of els) {
      const r0 = el.getBoundingClientRect();
      if (r0.width < 4 || r0.height < 4) continue;
      el.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' });
      const r = shownPart(el);
      if (r.right - r.left < 4 || r.bottom - r.top < 4) continue;
      const x = (r.left + r.right) / 2;
      const y = (r.top + r.bottom) / 2;
      if (x < 0 || y < 0 || x >= vw() || y >= vh()) continue;
      const hit = document.elementFromPoint(x, y);
      if (!hit || hit === el || el.contains(hit) || hit.contains(el)) continue;
      const lab = hit.closest('label') as HTMLLabelElement | null;
      if (lab && lab.control === el) continue;
      const key = desc(el) + '|' + desc(hit);
      if (seen.has(key)) continue;
      seen.add(key);
      o.items.push({
        key: 'covered ' + key,
        message: `${el.tagName.toLowerCase()} "${textOf(el) || el.getAttribute('aria-label') || ''}" (${desc(el)}) is covered by ${desc(hit)}`,
        selector: desc(el),
      });
    }
    // Fixed and sticky bars at the top of the screen.
    const bars = allElements()
      .filter((el) => {
        const p = getComputedStyle(el).position;
        return p === 'fixed' || p === 'sticky';
      })
      .slice(0, 50);
    const done = new Set<string>();
    for (const a of Array.from(document.querySelectorAll('a[href^="#"]')).slice(0, 300)) {
      const raw = a.getAttribute('href') ?? '';
      let id = '';
      try {
        id = decodeURIComponent(raw.slice(1));
      } catch {
        continue;
      }
      if (!id || id.startsWith('/') || id.startsWith('!') || done.has(id) || done.size >= 50) continue;
      const target = document.getElementById(id);
      if (!target || !visible(target)) continue;
      done.add(id);
      target.scrollIntoView({ block: 'start', behavior: 'instant' });
      const t = target.getBoundingClientRect();
      for (const bar of bars) {
        const b = bar.getBoundingClientRect();
        if (b.top > 1 || b.bottom <= 0 || b.height > vh() / 2) continue;
        if (b.right <= t.left || b.left >= t.right) continue;
        if (t.top < b.bottom - 1) {
          o.items.push({
            key: 'anchor ' + id,
            message: `the target of link "#${id}" (${desc(target)}) scrolls under ${desc(bar)}; set scroll-padding-top to the bar's height`,
            selector: desc(target),
          });
          break;
        }
      }
    }
    scrollTop();
    return o;
  };

  // ---------- conventions ----------

  const onDefaultScale = (v: number) => {
    if (v <= 2.25) return true;
    const step = v <= 96.5 ? 4 : 8;
    const rem = v % step;
    return rem <= 0.5 || rem >= step - 0.5;
  };

  // V-08: spacing values come from one scale.
  const spacing = (scale: number[] | null): Out => {
    const o = newOut();
    const values = new Map<number, { n: number; el: Element }>();
    const excluded = new Map<number, { n: number; el: Element }>();
    let total = 0;
    for (const el of allElements()) {
      const cs = getComputedStyle(el);
      const dev = devFor(el, 'V-08');
      const vals: number[] = [];
      for (const p of ['marginTop', 'marginBottom', 'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft'] as const) vals.push(px(cs[p]));
      const ml = px(cs.marginLeft);
      const mr = px(cs.marginRight);
      // Equal side margins centre a block (margin: auto); very large ones are
      // auto margins in flex rows. Neither is a spacing choice.
      if (!(ml === mr && ml > 0)) for (const m of [ml, mr]) if (Math.abs(m) <= 128) vals.push(m);
      if (/flex|grid/.test(cs.display)) for (const g of [cs.rowGap, cs.columnGap]) if (g !== 'normal') vals.push(px(g));
      for (const raw of vals) {
        const v = r1(Math.abs(raw));
        if (v === 0) continue;
        if (dev >= 0) {
          const e = excluded.get(dev) ?? { n: 0, el };
          e.n++;
          excluded.set(dev, e);
          continue;
        }
        total++;
        const e = values.get(v) ?? { n: 0, el };
        e.n++;
        values.set(v, e);
      }
    }
    const ok = (v: number) => (scale ? scale.some((s) => Math.abs(s - v) <= 0.5) : onDefaultScale(v));
    const off = [...values.entries()].filter(([v]) => !ok(v)).sort((a, b) => b[1].n - a[1].n);
    const offCount = off.reduce((s, [, e]) => s + e.n, 0);
    const share = total ? (total - offCount) / total : 1;
    if (total > 0 && share < 0.9) {
      const list = off.slice(0, 8).map(([v, e]) => `${v}px ×${e.n} (${desc(e.el)})`).join(', ');
      o.items.push({
        key: 'spacing',
        message: `${Math.round(share * 100)}% of ${total} spacing values are on the scale (${scale ? 'style.spacing.scale' : 'default: 1, 2, multiples of 4 up to 96, then of 8'}); ${values.size} distinct values; off the scale: ${list}`,
        selector: off[0] ? desc(off[0][1].el) : undefined,
      });
    }
    for (const [dev, e] of excluded) o.declared.push({ key: 'spacing', message: `${e.n} spacing values on elements such as ${desc(e.el)}`, selector: desc(e.el), dev });
    o.notes.push(`spacing: ${total} values, ${values.size} distinct, ${Math.round(share * 100)}% on the scale`);
    return o;
  };

  const flowKids = (el: Element): Element[] =>
    Array.from(el.children).filter((k) => {
      if (!visible(k)) return false;
      const cs = getComputedStyle(k);
      return cs.display !== 'inline' && cs.display !== 'contents' && cs.position !== 'absolute' && cs.position !== 'fixed' && cs.float === 'none';
    });
  // Siblings are of one kind when they share the tag and the first class:
  // ".item" and ".item.odd" are one kind with a modifier.
  const signature = (el: Element) => el.tagName + '.' + (typeof el.className === 'string' ? (el.className.trim().split(/\s+/)[0] ?? '') : '');

  // V-09: siblings of one kind have equal gaps; the container owns the spacing.
  const gaps = (): Out => {
    const o = newOut();
    for (const parent of allElements()) {
      const kids = flowKids(parent);
      if (kids.length < 3) continue;
      const pcs = getComputedStyle(parent);
      // Runs of three or more consecutive siblings of one kind.
      let start = 0;
      for (let i = 1; i <= kids.length; i++) {
        if (i < kids.length && signature(kids[i]) === signature(kids[start])) continue;
        const run = kids.slice(start, i);
        start = i;
        if (run.length < 3) continue;
        const rs = run.map((k) => k.getBoundingClientRect());
        const h: number[] = [];
        const v: number[] = [];
        // Rows: items whose tops are within 2 px.
        const rows: DOMRect[][] = [];
        for (const r of rs) {
          const row = rows.find((rw) => Math.abs(rw[0].top - r.top) <= 2);
          if (row) row.push(r);
          else rows.push([r]);
        }
        for (const row of rows) {
          row.sort((a, b) => a.left - b.left);
          for (let k = 1; k < row.length; k++) h.push(row[k].left - row[k - 1].right);
        }
        rows.sort((a, b) => a[0].top - b[0].top);
        for (let k = 1; k < rows.length; k++) v.push(Math.min(...rows[k].map((r) => r.top)) - Math.max(...rows[k - 1].map((r) => r.bottom)));
        for (const [axis, g] of [['horizontal', h], ['vertical', v]] as const) {
          if (g.length < 2) continue;
          const min = Math.min(...g);
          const max = Math.max(...g);
          if (max - min > 2 && min > -1) {
            emit(o, 'V-09', parent, 'gaps ' + desc(parent) + axis,
              `${run.length} × ${one(run[0])} in ${desc(parent)}: ${axis} gaps ${[...new Set(g.map((x) => Math.round(x)))].join(', ')} px`);
          }
        }
      }
      // A flex or grid container with gap whose children add their own margin.
      if (/flex|grid/.test(pcs.display) && (px(pcs.rowGap) > 0 || px(pcs.columnGap) > 0)) {
        const row = pcs.display.includes('flex') && pcs.flexDirection.startsWith('row');
        const col = pcs.display.includes('flex') && pcs.flexDirection.startsWith('column');
        const margined = kids.filter((k) => {
          const cs = getComputedStyle(k);
          const ml = px(cs.marginLeft);
          const mr = px(cs.marginRight);
          const side = ml !== mr && (ml !== 0 || mr !== 0) && Math.max(ml, mr) <= 128;
          const vert = px(cs.marginTop) !== 0 || px(cs.marginBottom) !== 0;
          return row ? side : col ? vert : side || vert;
        });
        if (margined.length > 0) {
          emit(o, 'V-09', parent, 'mixed ' + desc(parent),
            `${desc(parent)} sets gap and ${margined.length} of its children add their own margin (${one(margined[0])}); let the container own the spacing`);
        }
      }
    }
    return o;
  };

  // V-10: left edges snap to a few columns, without near-misses.
  const edges = (grid: StyleArgs['grid']): Out => {
    const o = newOut();
    const limit = vh() * 3;
    const xs = new Map<number, { n: number; el: Element }>();
    const W = vw();
    for (const el of Array.from(document.querySelectorAll('h1, h2, h3, h4, h5, h6, p, li, img, video, picture, figure, blockquote, pre, table, button, form, dl'))) {
      if (!visible(el)) continue;
      const r = el.getBoundingClientRect();
      if (r.top > limit || r.bottom < 0 || r.right <= 0 || r.left >= W) continue;
      const cs = getComputedStyle(el);
      if (cs.textAlign === 'center' && !el.matches('img, video, picture, figure, table')) continue;
      const parent = el.parentElement;
      if (parent) {
        const p = parent.getBoundingClientRect();
        const lg = r.left - p.left - px(getComputedStyle(parent).paddingLeft);
        const rg = p.right - r.right - px(getComputedStyle(parent).paddingRight);
        if (lg > 4 && Math.abs(lg - rg) <= 2) continue; // centred, not aligned to an edge
      }
      if (devFor(el, 'V-10') >= 0) {
        emit(o, 'V-10', el, 'declared ' + desc(el), `${desc(el)} starts at x=${Math.round(r.left)}`);
        continue;
      }
      const x = Math.round(r.left);
      const e = xs.get(x) ?? { n: 0, el };
      e.n++;
      xs.set(x, e);
    }
    const sorted = [...xs.keys()].sort((a, b) => a - b);
    let clusters = 0;
    for (let i = 0; i < sorted.length; i++) if (i === 0 || sorted[i] - sorted[i - 1] > 4) clusters++;
    const allowed = grid ? grid.columns + 1 : 8;
    if (clusters > allowed) {
      o.items.push({ key: 'edges', message: `${clusters} distinct left edges in the first three screens (want at most ${allowed}): x = ${sorted.join(', ')}` });
    }
    for (let i = 0; i < sorted.length; i++) {
      for (let j = i + 1; j < sorted.length && sorted[j] - sorted[i] <= 3; j++) {
        const a = xs.get(sorted[i]) as { n: number; el: Element };
        const b = xs.get(sorted[j]) as { n: number; el: Element };
        if (a.n >= 2 && b.n >= 2) {
          o.items.push({
            key: `near ${sorted[i]}`,
            message: `near-miss, likely a defect: ${a.n} blocks start at x=${sorted[i]} (${desc(a.el)}) and ${b.n} at x=${sorted[j]} (${desc(b.el)})`,
            selector: desc(b.el),
          });
        }
      }
    }
    if (grid) {
      const width = Math.min(grid.maxWidth, W - 2 * grid.margin);
      const x0 = (W - width) / 2;
      const col = (width - grid.gutter * (grid.columns - 1)) / grid.columns;
      const starts = Array.from({ length: grid.columns }, (_, i) => x0 + i * (col + grid.gutter));
      const offGrid = sorted.filter((x) => !starts.some((s) => Math.abs(s - x) <= 2));
      if (offGrid.length) {
        o.items.push({
          key: 'grid',
          message: `${offGrid.length} left edges are not on a column of the ${grid.columns}-column grid: ${offGrid.slice(0, 6).map((x) => `x=${x} (${desc((xs.get(x) as { el: Element }).el)})`).join(', ')}`,
        });
      }
    }
    o.notes.push(`edges: ${clusters} clusters of left edges`);
    return o;
  };

  const MONO = /mono|code|courier|consolas|menlo/i;
  const family = (cs: CSSStyleDeclaration) => cs.fontFamily.split(',')[0].replace(/["']/g, '').trim().toLowerCase();

  // V-11: few sizes, few weights, few families, from a scale.
  const type = (a: StyleArgs): Out => {
    const o = newOut();
    const sizes = new Map<number, Element>();
    const weights = new Map<string, Element>();
    const families = new Map<string, Element>();
    const devs = new Map<number, Element>();
    const seen = new Set<Element>();
    for (const t of textNodes()) {
      const el = t.parentElement as Element;
      if (seen.has(el)) continue;
      seen.add(el);
      const dev = devFor(el, 'V-11');
      if (dev >= 0) {
        devs.set(dev, el);
        continue;
      }
      const cs = getComputedStyle(el);
      const size = half(px(cs.fontSize));
      if (!sizes.has(size)) sizes.set(size, el);
      if (!weights.has(cs.fontWeight)) weights.set(cs.fontWeight, el);
      if (!MONO.test(cs.fontFamily) && !families.has(family(cs))) families.set(family(cs), el);
    }
    const s = [...sizes.keys()].sort((x, y) => x - y);
    const ex = (m: Map<string | number, Element>, k: string | number) => desc(m.get(k) as Element);
    if (s.length > a.maxSizes) o.items.push({ key: 'sizes', message: `${s.length} font sizes (want at most ${a.maxSizes}): ${s.join(', ')} px` });
    const near: string[] = [];
    for (let i = 1; i < s.length; i++) if (s[i] / s[i - 1] < 1.1) near.push(`${s[i - 1]}/${s[i]} (${ex(sizes, s[i])})`);
    if (near.length) o.items.push({ key: 'near-sizes', message: `near-duplicate font sizes, less than 1.1 apart: ${near.slice(0, 8).join(', ')} px` });
    if (a.typeScale) {
      const off = s.filter((x) => !(a.typeScale as number[]).some((y) => Math.abs(x - y) <= 0.5));
      if (off.length) o.items.push({ key: 'off-scale', message: `font sizes not on style.type.scale: ${off.map((x) => `${x} (${ex(sizes, x)})`).slice(0, 8).join(', ')}` });
    }
    if (weights.size > a.maxWeights) {
      o.items.push({ key: 'weights', message: `${weights.size} font weights (want at most ${a.maxWeights}): ${[...weights.keys()].sort().map((w) => `${w} (${ex(weights, w)})`).join(', ')}` });
    }
    if (families.size > a.maxFamilies) {
      o.items.push({ key: 'families', message: `${families.size} font families besides monospace (want at most ${a.maxFamilies}): ${[...families.keys()].join(', ')}` });
    }
    for (const [dev, el] of devs) o.declared.push({ key: 'type', message: `type of ${desc(el)} and similar`, selector: desc(el), dev });
    o.notes.push(`type: ${s.length} sizes (${s.join(', ')}), ${weights.size} weights, ${families.size} families`);
    return o;
  };

  // V-12: body text has a readable measure and leading.
  const measure = (m: StyleArgs['measure']): Out => {
    const o = newOut();
    for (const el of Array.from(document.querySelectorAll('p, li, dd, blockquote'))) {
      if (!visible(el) || el.querySelector('p, ul, ol, div, li, table, pre')) continue;
      const text = (el.textContent ?? '').replace(/\s+/g, ' ').trim();
      if (text.length < 100) continue;
      const ls = lines(rectsOf(el));
      if (ls.length === 0) continue;
      const widths = ls.map((l) => Math.max(...l.map((r) => r.right)) - Math.min(...l.map((r) => r.left)));
      const full = Math.max(...widths);
      const effective = ls.length === 1 ? 1 : ls.length - 1 + widths[widths.length - 1] / full;
      const perLine = Math.round(text.length / effective);
      const cs = getComputedStyle(el);
      if (perLine > m.max) {
        const hard = perLine > m.hardMax;
        emit(o, 'V-12', el, 'measure ' + desc(el),
          `${hard ? 'likely defect: ' : ''}"${snip(text)}" (${desc(el)}) runs at about ${perLine} characters per line at ${half(px(cs.fontSize))} px (want ${m.min}–${m.max}${hard ? `, never above ${m.hardMax}` : ''})`);
      } else if (perLine < m.min && ls.length >= 3 && full < 0.8 * vw()) {
        // A paragraph that already spans the width of a phone screen cannot
        // be wider; a narrow measure is reported only for narrow columns.
        emit(o, 'V-12', el, 'narrow ' + desc(el), `"${snip(text)}" (${desc(el)}) runs at about ${perLine} characters per line (want at least ${m.min})`);
      }
      const lh = cs.lineHeight === 'normal' ? 1.2 : px(cs.lineHeight) / px(cs.fontSize);
      if (lh < 1.3 || lh > 1.7) emit(o, 'V-12', el, 'leading ' + desc(el), `body text ${desc(el)} has line height ${lh.toFixed(2)} (want 1.3–1.7)`);
    }
    for (const h of Array.from(document.querySelectorAll('h1, h2, h3, h4, h5, h6'))) {
      if (!visible(h)) continue;
      if (lines(textNodes(h, 50).flatMap(rectsOf)).length < 2) continue;
      const cs = getComputedStyle(h);
      const lh = cs.lineHeight === 'normal' ? 1.2 : px(cs.lineHeight) / px(cs.fontSize);
      if (lh < 1.0 || lh > 1.3) emit(o, 'V-12', h, 'heading-leading ' + desc(h), `heading "${textOf(h)}" (${desc(h)}) wraps with line height ${lh.toFixed(2)} (want 1.0–1.3)`);
    }
    return o;
  };

  // V-13: one style per heading level.
  const headings = (): Out => {
    const o = newOut();
    for (let lvl = 1; lvl <= 6; lvl++) {
      const styles = new Map<string, Element>();
      for (const h of Array.from(document.querySelectorAll(`h${lvl}`))) {
        if (!visible(h)) continue;
        if (devFor(h, 'V-13') >= 0) {
          emit(o, 'V-13', h, 'declared ' + desc(h), `h${lvl} "${textOf(h)}" uses its own style`);
          continue;
        }
        const cs = getComputedStyle(h);
        const k = `${half(px(cs.fontSize))}px/${cs.fontWeight}/${family(cs)}`;
        if (!styles.has(k)) styles.set(k, h);
      }
      if (styles.size > 1) {
        o.items.push({
          key: `h${lvl}`,
          message: `h${lvl} has ${styles.size} styles: ${[...styles.entries()].map(([k, h]) => `${k} ("${snip(textOf(h), 30)}")`).join('; ')}`,
          selector: desc([...styles.values()][1]),
        });
      }
    }
    return o;
  };

  // contentBands returns the vertical extents of a container's visible
  // content (text lines and media), merged where they touch.
  const contentBands = (root: Element): { top: number; bottom: number }[] => {
    const rs: { top: number; bottom: number }[] = textNodes(root, 800).flatMap(rectsOf);
    for (const m of Array.from(root.querySelectorAll('img, video, svg, button, input, iframe, canvas'))) {
      if (!visible(m)) continue;
      const r = m.getBoundingClientRect();
      rs.push({ top: r.top, bottom: r.bottom });
    }
    rs.sort((a, b) => a.top - b.top);
    const bands: { top: number; bottom: number }[] = [];
    for (const r of rs) {
      const last = bands[bands.length - 1];
      if (last && r.top <= last.bottom + 1) last.bottom = Math.max(last.bottom, r.bottom);
      else bands.push({ top: r.top, bottom: r.bottom });
    }
    return bands;
  };

  // V-14: more space between groups than within them.
  const structure = (): Out => {
    const o = newOut();
    const prevVisible = (el: Element) => {
      let e = el.previousElementSibling;
      while (e && !visible(e)) e = e.previousElementSibling;
      return e;
    };
    const nextVisible = (el: Element) => {
      let e = el.nextElementSibling;
      while (e && !visible(e)) e = e.nextElementSibling;
      return e;
    };
    for (const h of Array.from(document.querySelectorAll('h1, h2, h3, h4'))) {
      if (!visible(h)) continue;
      const p = prevVisible(h);
      const n = nextVisible(h);
      if (!p || !n) continue;
      const r = h.getBoundingClientRect();
      const above = r.top - p.getBoundingClientRect().bottom;
      const below = n.getBoundingClientRect().top - r.bottom;
      if (above < 0 || below <= 0) continue;
      if (above < 1.5 * below) {
        emit(o, 'V-14', h, 'heading ' + desc(h),
          `heading "${textOf(h)}" (${desc(h)}) has ${Math.round(above)} px above and ${Math.round(below)} px below; it should sit clearly closer to its own content`);
      }
    }
    const sections = Array.from(document.querySelectorAll('section')).filter(visible);
    for (const s of sections) {
      const n = nextVisible(s);
      if (!n || n.tagName !== 'SECTION') continue;
      const a = contentBands(s);
      const b = contentBands(n);
      if (a.length < 2 || b.length === 0) continue;
      const intra = (bs: { top: number; bottom: number }[]) => Math.max(0, ...bs.slice(1).map((x, i) => x.top - bs[i].bottom));
      const inter = b[0].top - a[a.length - 1].bottom;
      const inside = Math.max(intra(a), intra(b));
      if (inter <= inside) {
        emit(o, 'V-14', n, 'section ' + desc(n),
          `${Math.round(inter)} px between ${desc(s)} and ${desc(n)}, but ${Math.round(inside)} px inside one of them; sections should be further apart than their parts`);
      }
    }
    return o;
  };

  // V-15: colours resolve to the declared palette, and there are few of them.
  const colours = (a: StyleArgs): Out => {
    const o = newOut();
    type C = { c: number[]; lab: number[]; n: number; prop: string; el: Element };
    const found = new Map<string, C>();
    const devs = new Map<number, Element>();
    const note = (css: string, prop: string, el: Element) => {
      const c = rgba(css);
      if (!c || c[3] < 0.1) return;
      const k = hex(c);
      const e = found.get(k) ?? { c, lab: oklab(c), n: 0, prop, el };
      e.n++;
      found.set(k, e);
    };
    for (const el of allElements()) {
      const dev = devFor(el, 'V-15');
      if (dev >= 0) {
        devs.set(dev, el);
        continue;
      }
      const cs = getComputedStyle(el);
      if (Array.from(el.childNodes).some((n) => n.nodeType === Node.TEXT_NODE && (n.nodeValue ?? '').trim())) note(cs.color, 'color', el);
      note(cs.backgroundColor, 'background-color', el);
      for (const side of ['Top', 'Right', 'Bottom', 'Left'] as const) {
        if (px(cs.getPropertyValue(`border-${side.toLowerCase()}-width`)) > 0 && cs.getPropertyValue(`border-${side.toLowerCase()}-style`) !== 'none') {
          note(cs.getPropertyValue(`border-${side.toLowerCase()}-color`), 'border-color', el);
        }
      }
      if (el instanceof SVGElement && el.matches('path, circle, rect, line, polyline, polygon, ellipse')) {
        if (cs.fill !== 'none') note(cs.fill, 'fill', el);
        if (cs.stroke !== 'none') note(cs.stroke, 'stroke', el);
      }
    }
    const all = [...found.entries()].sort((x, y) => y[1].n - x[1].n);
    // Merge colours closer than 0.02 in OKLab.
    const clusters: { lead: string; members: string[] }[] = [];
    for (const [k, e] of all) {
      const c = clusters.find((cl) => dE((found.get(cl.lead) as C).lab, e.lab) <= 0.02);
      if (c) c.members.push(k);
      else clusters.push({ lead: k, members: [k] });
    }
    const near = clusters.filter((c) => c.members.length > 1);
    if (near.length) {
      o.items.push({
        key: 'near-colours',
        message: `${near.length} groups of near-duplicate colours (closer than ΔE 0.02 in OKLab): ${near.slice(0, 6).map((c) => c.members.slice(0, 4).join(' ≈ ')).join('; ')}`,
      });
    }
    if (a.colors.length) {
      const palette = a.colors.map((h) => oklab(rgba(h) as number[]));
      const off = all.filter(([, e]) => palette.every((p) => dE(p, e.lab) > 0.02));
      if (off.length) {
        o.items.push({
          key: 'off-palette',
          message: `${off.length} colours are not in the palette: ${off.slice(0, 8).map(([k, e]) => `${k} (${e.prop}, ${desc(e.el)})`).join(', ')}`,
          selector: desc(off[0][1].el),
        });
      }
    }
    if (clusters.length > a.maxColors) {
      o.items.push({ key: 'colour-count', message: `${clusters.length} distinct colours after merging near-duplicates (want at most ${a.maxColors})` });
    }
    for (const [dev, el] of devs) o.declared.push({ key: 'colours', message: `colours of ${desc(el)} and similar`, selector: desc(el), dev });
    o.notes.push(`colours: ${found.size} distinct, ${clusters.length} after merging within ΔE 0.02`);
    return o;
  };

  // V-16: one accent, used for actions. Returns the accent for the
  // screenshot measurement on the Node side.
  const accent = (declared: string | null): Out & { accent: string | null } => {
    const o = newOut();
    const c = accentColor(declared);
    if (!c) {
      o.notes.push('accent: no strongly coloured button or link found; set style.accent to check it');
      return { ...o, accent: null };
    }
    const misuse = allElements().filter((el) => isAccent(el, c) && !isInteractive(el) && !el.closest(INTERACTIVE));
    for (const el of misuse.slice(0, 12)) {
      emit(o, 'V-16', el, 'accent ' + desc(el), `${desc(el)} ("${textOf(el)}") uses the accent ${hex(c)} as its background but is not an action`);
    }
    o.notes.push(`accent: ${hex(c)}${declared ? ' (declared)' : ' (most frequent coloured button background)'}`);
    return { ...o, accent: hex(c) };
  };

  // V-17: icons are one family: one size per group, one style per page.
  const icons = (): Out => {
    const o = newOut();
    const groups = new Map<Element, { sizes: Map<number, Element> }>();
    let outline = 0;
    let filled = 0;
    let outlineEx: Element | null = null;
    let filledEx: Element | null = null;
    const strokes = new Map<number, Element>();
    for (const svg of Array.from(document.querySelectorAll('svg'))) {
      if (!visible(svg)) continue;
      const r = svg.getBoundingClientRect();
      const size = Math.round(Math.max(r.width, r.height));
      if (size < 8 || size > 64) continue;
      if (devFor(svg, 'V-17') >= 0) {
        emit(o, 'V-17', svg, 'declared ' + desc(svg), `icon ${desc(svg)}`);
        continue;
      }
      const g = svg.parentElement?.closest('nav, [role=toolbar], [role=menubar], ul, ol, header, footer') ?? svg.parentElement?.parentElement ?? document.body;
      const e = groups.get(g) ?? { sizes: new Map() };
      if (!e.sizes.has(size)) e.sizes.set(size, svg);
      groups.set(g, e);
      let st = 0;
      let fi = 0;
      const vb = (svg as SVGSVGElement).viewBox?.baseVal;
      const scale = vb && vb.width > 0 ? r.width / vb.width : 1;
      for (const s of Array.from(svg.querySelectorAll('path, circle, rect, line, polyline, polygon, ellipse'))) {
        const cs = getComputedStyle(s);
        const sw = px(cs.strokeWidth);
        if (cs.stroke !== 'none' && sw > 0 && cs.fill === 'none') {
          st++;
          const w = Math.round(sw * scale * 4) / 4;
          if (!strokes.has(w)) strokes.set(w, svg);
        } else if (cs.fill !== 'none') fi++;
      }
      if (st === 0 && fi === 0) continue;
      if (st >= fi) {
        outline++;
        outlineEx ??= svg;
      } else {
        filled++;
        filledEx ??= svg;
      }
    }
    for (const [g, e] of groups) {
      let count = 0;
      for (const svg of Array.from(g.querySelectorAll('svg'))) if (visible(svg)) count++;
      if (count >= 3 && e.sizes.size > 1) {
        o.items.push({ key: 'icon-sizes ' + desc(g), message: `icons in ${desc(g)} come in ${e.sizes.size} sizes: ${[...e.sizes.keys()].sort((a, b) => a - b).join(', ')} px`, selector: desc(g) });
      }
    }
    if (outline >= 2 && filled >= 2) {
      o.items.push({
        key: 'icon-style',
        message: `${outline} outline icons (${desc(outlineEx as Element)}) and ${filled} filled icons (${desc(filledEx as Element)}) on one page`,
      });
    }
    if (strokes.size > 1) {
      o.items.push({ key: 'icon-stroke', message: `outline icons use ${strokes.size} stroke widths: ${[...strokes.keys()].sort((a, b) => a - b).join(', ')} px` });
    }
    return o;
  };

  // V-18: one dominant element and one primary action in the first screen.
  const dominance = (declared: string | null): Out => {
    const o = newOut();
    const H = vh();
    const sizes = new Map<Element, number>();
    for (const t of textNodes()) {
      const el = t.parentElement as Element;
      if (sizes.has(el)) continue;
      const rs = rectsOf(t);
      if (!rs.some((r) => r.top < H && r.bottom > 0)) continue;
      if (devFor(el, 'V-18') >= 0) continue;
      sizes.set(el, half(px(getComputedStyle(el).fontSize)));
    }
    const entries = [...sizes.entries()].sort((a, b) => b[1] - a[1]);
    if (entries.length > 1) {
      const top = entries[0][1];
      const tops = entries.filter(([el, s]) => s === top && !entries.some(([o2, s2]) => s2 === top && o2 !== el && o2.contains(el)));
      if (tops.length > 1) {
        o.items.push({ key: 'two-dominant', message: `${tops.length} elements share the largest size ${top} px in the first screen: ${tops.slice(0, 4).map(([el]) => `"${textOf(el)}"`).join(', ')}`, selector: desc(tops[1][0]) });
      }
      const next = entries.find(([, s]) => s < top);
      if (next && top / next[1] < 1.5) {
        o.items.push({ key: 'weak-dominant', message: `the largest text in the first screen (${top} px, "${textOf(entries[0][0])}") is only ${(top / next[1]).toFixed(2)} × the next size (${next[1]} px); want at least 1.5 ×` });
      }
    }
    const c = accentColor(declared);
    if (c) {
      const prim = Array.from(document.querySelectorAll(INTERACTIVE)).filter((el) => {
        if (!visible(el) || !isAccent(el, c) || devFor(el, 'V-18') >= 0) return false;
        const r = el.getBoundingClientRect();
        return r.top < H && r.bottom > 0;
      });
      if (prim.length > 1) {
        o.items.push({ key: 'primaries', message: `${prim.length} accent-coloured actions in the first screen: ${prim.slice(0, 4).map((el) => `"${textOf(el)}"`).join(', ')}; keep one primary action`, selector: desc(prim[1]) });
      }
    }
    return o;
  };

  // V-19: proportions come from a declared set; cards in one row are one height.
  const proportions = (set: number[] | null): Out => {
    const o = newOut();
    const ratios: { r: number; el: Element }[] = [];
    for (const el of Array.from(document.querySelectorAll('img, video, iframe, canvas'))) {
      if (!visible(el)) continue;
      const b = el.getBoundingClientRect();
      if (b.width < 48 || b.height < 48) continue;
      if (devFor(el, 'V-19') >= 0) {
        emit(o, 'V-19', el, 'declared ' + desc(el), `media ${desc(el)} at ${(b.width / b.height).toFixed(2)}`);
        continue;
      }
      ratios.push({ r: b.width / b.height, el });
    }
    ratios.sort((a, b) => a.r - b.r);
    const clusters: { r: number; el: Element; n: number }[] = [];
    for (const x of ratios) {
      const c = clusters.find((cl) => Math.abs(cl.r - x.r) / cl.r <= 0.03);
      if (c) c.n++;
      else clusters.push({ ...x, n: 1 });
    }
    if (set) {
      const off = clusters.filter((c) => !set.some((s) => Math.abs(s - c.r) / s <= 0.03));
      if (off.length) o.items.push({ key: 'ratios', message: `media proportions outside style.proportions: ${off.map((c) => `${c.r.toFixed(2)} (${desc(c.el)})`).join(', ')}` });
    } else if (clusters.length > 3) {
      o.items.push({ key: 'ratios', message: `media use ${clusters.length} proportions: ${clusters.map((c) => `${c.r.toFixed(2)} ×${c.n}`).join(', ')}; keep a small declared set` });
    }
    // Cards: boxes with a background, border or shadow, side by side.
    const boxed = (el: Element) => {
      const cs = getComputedStyle(el);
      return bgOf(el) !== null || px(cs.borderTopWidth) > 0 || cs.boxShadow !== 'none';
    };
    for (const parent of allElements()) {
      const kids = flowKids(parent).filter((k) => boxed(k) && k.getBoundingClientRect().width > 100 && k.getBoundingClientRect().height > 40);
      const bySig = new Map<string, Element[]>();
      for (const k of kids) bySig.set(signature(k), [...(bySig.get(signature(k)) ?? []), k]);
      for (const group of bySig.values()) {
        if (group.length < 2) continue;
        const rows = new Map<number, Element[]>();
        for (const k of group) {
          const t = Math.round(k.getBoundingClientRect().top);
          const key = [...rows.keys()].find((x) => Math.abs(x - t) <= 2) ?? t;
          rows.set(key, [...(rows.get(key) ?? []), k]);
        }
        for (const row of rows.values()) {
          if (row.length < 2) continue;
          const hs = row.map((k) => Math.round(k.getBoundingClientRect().height));
          if (Math.max(...hs) - Math.min(...hs) > 4) {
            emit(o, 'V-19', row[0], 'cards ' + desc(row[0]), `${row.length} × ${one(row[0])} in one row differ in height: ${hs.join(', ')} px`);
          }
        }
      }
    }
    return o;
  };

  // V-20: headline, then the primary action, both in the first screen.
  const readingPath = (declared: string | null): Out => {
    const o = newOut();
    const h1 = Array.from(document.querySelectorAll('h1')).find(visible) ?? null;
    const c = accentColor(declared);
    let primary = Array.from(document.querySelectorAll('[data-primary]')).find(visible) ?? null;
    if (!primary && c) {
      const all = Array.from(document.querySelectorAll(INTERACTIVE)).filter((el) => visible(el) && isAccent(el, c));
      primary = all.find((el) => h1 && h1.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) ?? all[0] ?? null;
    }
    if (!primary) {
      o.notes.push('reading path: no primary action found (mark it with data-primary or set style.accent)');
      return o;
    }
    const r = primary.getBoundingClientRect();
    const name = `primary action "${textOf(primary)}" (${desc(primary)})`;
    if (r.bottom > vh() || r.top < 0) emit(o, 'V-20', primary, 'below', `${name} is not in the first screen: it starts at y=${Math.round(r.top)} on a ${vh()} px screen`);
    if (h1) {
      if (h1.compareDocumentPosition(primary) & Node.DOCUMENT_POSITION_PRECEDING) emit(o, 'V-20', primary, 'order', `${name} comes before the h1 in the page`);
      else if (r.bottom < h1.getBoundingClientRect().top) emit(o, 'V-20', primary, 'above', `${name} is shown above the h1`);
    } else {
      o.notes.push('reading path: the page has no visible h1');
    }
    return o;
  };

  // V-21: which declared deviations match something on this page.
  const deviationMatches = (): { selector: string; rule: string; matched: number; error?: string }[] =>
    deviations.map((d) => {
      try {
        return { selector: d.selector, rule: d.rule, matched: document.querySelectorAll(d.selector).length };
      } catch (err) {
        return { selector: d.selector, rule: d.rule, matched: 0, error: (err as Error).message };
      }
    });

  const run = <T>(f: () => T): T => {
    reset();
    clipCache.clear();
    return f();
  };

  (window as unknown as Record<string, unknown>).__apv = {
    overflow: () => run(overflow),
    overlap: () => run(overlap),
    clipped: () => run(clipped),
    wraps: () => run(wraps),
    orphans: () => run(orphans),
    covered: () => run(covered),
    conventions: (a: StyleArgs) => {
      const out: Record<string, Out & { accent?: string | null }> = {};
      const steps: [string, () => Out][] = [
        ['V-08', () => spacing(a.spacingScale)],
        ['V-09', gaps],
        ['V-10', () => edges(a.grid)],
        ['V-11', () => type(a)],
        ['V-12', () => measure(a.measure)],
        ['V-13', headings],
        ['V-14', structure],
        ['V-15', () => colours(a)],
        ['V-16', () => accent(a.accent)],
        ['V-17', icons],
        ['V-18', () => dominance(a.accent)],
        ['V-19', () => proportions(a.proportions)],
        ['V-20', () => readingPath(a.accent)],
      ];
      for (const [rule, f] of steps) {
        try {
          out[rule] = run(f);
        } catch (err) {
          out[rule] = { items: [], declared: [], notes: [`the measurement failed: ${(err as Error).message}`] };
        }
      }
      return out;
    },
    deviationMatches,
  };
}
