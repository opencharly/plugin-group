# plugin-group

The `group` check verb: whether a group exists where the check runs, its number, and who is in it.

## What it provides

- `verb:group` — takes the `name` of a group, and `present`, which is `true` unless the check writes `false`. The
  check passes when the group exists and everything else it names holds, or, with `present: false` alone, when
  there is no such group.
- `gid` is the number of the group.
- `user` names accounts that must be in the group. It counts an account's primary group and its extra ones.

The verb needs a shell and `getent` where the check runs, and `id` when the check names an account. When it
cannot ask, the check ends with an error; it never counts as "no such group".

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the group:

```yaml
- check: the service may use the graphics card
  group: {name: render, user: [app]}

- check: the group of the installer is gone
  group: {name: setup, present: false}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-group/plugin-group/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
