---
title: "Accessible Dark Mode Is More Than Contrast"
description: "Practical accessibility notes for a dark technical blog: contrast tokens, visible focus, reduced motion, semantic structure, and honest interactive controls."
date: "2026-12-05"
tags: ["accessibility", "css", "design"]
cover: ""
---

Dark interfaces are often treated as a color swap: flip the background to
near-black, set the text to white, and ship. That usually produces a page that
looks fine in a screenshot and is uncomfortable or unusable for people who
navigate with a keyboard, rely on screen readers, prefer reduced motion, or
simply read long articles on a bright screen.

Accessibility on a reading-focused site is mostly a set of small, deliberate
decisions. This is what that looks like in practice here.

## Contrast is the floor, not the finish line

WCAG 2.2 AA asks for a contrast ratio of at least 4.5:1 for normal text and
3:1 for large text and meaningful interface boundaries. Those ratios are a
minimum, not a target to hit exactly. On a dark theme, low-contrast muted text
is the most common failure.

This site defines a small set of color tokens and gives each one a job:

| Token | Example value | Role |
| --- | --- | --- |
| `--bg` | `#0a0c0f` | Page background |
| `--surface` | `#11151b` | Code blocks and inset surfaces |
| `--text` | `#e8ebf0` | Body copy and headings |
| `--text-muted` | `#a6afbd` | Secondary copy, descriptions |
| `--text-subtle` | `#7f8a9a` | Dates, metadata, comments |
| `--accent` | `#ffb86b` | Links, focus rings, active states |

The accent color is warm and easy to spot against charcoal, but color is never
the only signal. Links are underlined, the active navigation item has a
visible marker and an `aria-current` value, and focus states use an outline
as well as a color change.

```css
:root {
  --bg: #0a0c0f;
  --surface: #11151b;
  --text: #e8ebf0;
  --text-muted: #a6afbd;
  --accent: #ffb86b;
}

a:focus-visible,
button:focus-visible,
summary:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
  border-radius: 2px;
}
```

Borders still need to be perceptible. Surface and border tokens are kept
distinct so code blocks, tables, and inputs do not rely on subtle shadows.

## Focus must be obvious

Keyboard users should be able to move through the page in a logical order:
skip link, brand, navigation, main content, article links, footer. Every
interactive element needs a visible focus style that is not removed by a
blanket `outline: none` rule.

The first focusable element on every page is a skip link that jumps to
`#main`. It stays off-screen until focused, then appears at the top-left with
the same accent treatment as other focusable controls.

```html
<a class="skip-link" href="#main">Skip to content</a>
<!-- ... -->
<main id="main" tabindex="-1">
```

Code blocks are horizontally scrollable on narrow screens. Giving each `<pre>`
a `tabindex="0"` lets keyboard users focus it and scroll with the arrow keys
instead of being trapped by content that cannot be reached without a mouse.

## Motion should be opt-in

Transitions are useful for showing hover and focus changes, but they are not
decorative entertainment. The stylesheet uses short transitions for links and
buttons and includes a reduced-motion override:

```css
@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
    scroll-behavior: auto !important;
  }
}
```

There are no entrance animations, parallax effects, or auto-playing carousels
to disable. The reading-progress element updates instantly when reduced
motion is requested.

## Semantic structure pays for itself

A dark theme cannot compensate for a vague document outline. Templates use a
single `<main>`, one `<h1>` per page, and Markdown headings that start at
`##`. Navigation landmarks have accessible names, and the table of contents is
a `<nav>` labelled "Table of contents".

On long articles, the table of contents is a sticky sidebar on large screens
and a native `<details>` disclosure on smaller ones. Because it uses the
browser's built-in disclosure element, it remains keyboard accessible even if
scripting fails.

Heading anchor links are real links with labels:

```html
<h2 id="focus-must-be-obvious">
  Focus must be obvious
  <a class="heading-anchor" href="#focus-must-be-obvious"
     aria-label="Link to section: Focus must be obvious">#</a>
</h2>
```

They are useful for sharing a specific section, and the `aria-label` tells a
screen-reader user what activating the `#` link will do. `scroll-margin-top`
keeps anchored headings clear of the sticky header.

## Progress and copy controls screen readers can understand

Two small interactions exist on article pages.

The reading-progress indicator is a native `<progress>` element fixed at the
top of the viewport:

```html
<progress class="reading-progress" max="100" value="0"
          aria-label="Reading progress"></progress>
```

It has an implicit `progressbar` role and exposes its value to assistive
technology. JavaScript updates only the `value` property while scrolling; no
ARIA live region announces every percentage, which would be noisy.

Copy buttons are hidden in the HTML and revealed only when JavaScript runs:

```html
<button class="copy-btn" type="button" data-copy hidden
        aria-label="Copy code to clipboard">Copy</button>
```

When clicked, the button changes its visible text to "Copied" and a visually
hidden `role="status"` region announces the result. If the clipboard API is
unavailable, the status reports that copying failed rather than pretending to
succeed. Without JavaScript the button never appears, so there is no dead
control.

## Test with the keyboard first

Automated checks catch contrast and missing attributes, but they do not tell
you whether a page feels coherent. A quick manual pass catches most issues:

- Tab through the page from the top. Can you see every focus stop?
- Open the mobile table of contents with Enter or Space, then close it.
- Scroll a long code sample with the keyboard at a narrow viewport.
- Zoom to 200% and check that nothing is clipped or requires horizontal page
  scrolling.
- Turn on reduced motion and confirm that transitions are effectively gone.
- Navigate with a screen reader and check that headings and landmarks make
  sense without the visual layout.

None of this requires a heavy framework. It requires deciding that reading
comfort and keyboard access are part of the definition of done. For the
build-time side of the TOC and reading time, see
[Reading Time and Tables of Contents Without a Database](/blog/reading-time-and-tables-of-contents-without-a-database/).
