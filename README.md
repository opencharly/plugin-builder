# plugin-builder

The kind `builder`: what fills a root filesystem, or builds the packages of a package manager for a box.

## What it provides

- `kind:builder` — one of two things: the command that fills a root filesystem, or, for each package manager,
  the box its packages are built in.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly.

```yaml
pacstrap:
  builder:
    description: Fills an Arch Linux root filesystem.
    bootstrap:
      command: pacstrap -c -G -M /rootfs base

arch-build-box:
  from: arch-image
  description: The box that packages are built in.

python-env:
  builder:
    description: Builds the packages that pixi installs.
    manager:
      pixi: arch-build-box
```

- `description` is required, and exactly one of `bootstrap` and `manager`.
- `bootstrap` has a `command`, which fills `/rootfs`. `box`, optional, names the box the command runs in;
  without it, the command runs on the machine that builds. A `source` starts from it with
  `bootstrap: {builder: pacstrap}`.
- `manager` has one entry per package manager: its word, and the box. A project with more than one builder
  for a manager chooses in the box, with `build_with: {pixi: python-env}`.

`arch-image` is a `source` of the repository. Run `charly box validate` in the repository's root to check the
entry.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-builder/plugin-builder/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
