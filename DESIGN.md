# DESIGN.md — plugin-group: the verb `group`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the `group` check verb, which this repository serves. Its rules have ids of their own, `D-GROUP-<n>`.

**D-GROUP-1 The `group` check verb observes whether a group exists where the check runs, its number, and
who is in it.** Its `name`, and every account of `user`, names each as the system calls it. `present` is
`true` unless the check writes `false`; the check passes when the group exists and everything else it names
holds, or, with `present: false` alone, when there is no such group.

**D-GROUP-2 `gid` is the number of the group, 0 or more; `user` names accounts that must be in the group,
counting an account's primary group and its extra ones.**

**D-GROUP-3 The verb needs a shell and `getent` where the check runs, and `id` when the check names an
account.** When it cannot ask, the check ends with an error; that never counts as no such group.

## Shapes

`schema/group.cue` holds `#GroupCheck`: the name, `#PresenceFields`, `gid` and `user`.
