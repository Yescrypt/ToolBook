<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
-->

## What does this PR add or change?

<!-- One or two sentences. If it's a new tool, name it. If it's new commands, name the tool + category. -->

## Checklist

- [ ] Every command here is for **authorized use only** (systems you own or have written permission to test).
- [ ] Examples use only `example.com` / `example.org` / `example.net` (or a subdomain), or `10.0.0.1` / another RFC 1918 / RFC 5737 address — no real targets.
- [ ] Every command has an explanation in my own words (not copy-pasted from a man page), and the risk level (`passive` / `noisy` / `attack`) is honest.
- [ ] This isn't a near-duplicate of an existing command that only differs by a port or thread count — I used a `{{PLACEHOLDER}}` instead.
- [ ] `make validate` passes locally with no errors.
- [ ] If I changed an **existing** command's `id`, I didn't — `id`s must never change once merged (CI will catch this, but please double check).

## Behavior change?

<!-- Only if this PR changes documented behavior — otherwise delete this section. -->
