---
title: "Quick start"
description: "Run your first tldp command."
weight: 30
---

Once `tldp` is on your `PATH`:

```bash
tldp --help       # see the command tree
tldp version      # build info
```

This is a fresh scaffold, so the command tree is just `version` for now. Add
your first real command in `cli/`, build on the `tldp` library package,
and document it here.

A good first command usually fetches one thing and prints it as JSON, so the
output pipes straight into `jq` and the rest of your tools.
