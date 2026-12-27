// Package group is the `group` check verb: it observes whether a group exists where the check runs, its number,
// and who is in it (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package group

import (
	"context"
	"embed"
	"fmt"
	"slices"
	"strings"

	"github.com/opencharly/plugin-group/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-group", module, "schema", "group", observe)
}

// notFound is the exit status of getent(1) for a name that is not in the database.
const notFound = 2

func observe(ctx context.Context, check *sdk.VerbCheck, in params.GroupCheck) (spec.CheckOutput, error) {
	if !in.Present && (in.Gid != nil || len(in.User) > 0) {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "a group that must not exist has nothing to compare: write present: false alone")
	}
	stdout, stderr, exit, err := check.Run(ctx, "getent group -- "+shellquote.ShellQuote(string(in.Name)))
	if err != nil {
		return spec.CheckOutput{}, err
	}
	// getent takes a number for the group that has it, and a check names a group.
	if exit == notFound && stdout == "" || exit == 0 && strings.Contains(stdout, ":") && !strings.HasPrefix(stdout, string(in.Name)+":") {
		seen := fmt.Sprintf("there is no group %s", in.Name)
		if in.Present {
			return kit.Failf("%s", seen), nil
		}
		return kit.Observe(seen), nil
	}
	fields := strings.Split(stdout, ":") // <name>:<password>:<gid>:<accounts>
	if exit != 0 || len(fields) != 4 {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: exit status %d: %q", in.Name, exit, stdout+stderr)
	}
	seen := fmt.Sprintf("the group %s has gid %s", in.Name, fields[2])
	if !in.Present {
		return kit.Failf("%s", seen), nil
	}
	if in.Gid != nil && fields[2] != fmt.Sprint(*in.Gid) {
		return kit.Failf("%s: gid: expected %d", seen, *in.Gid), nil
	}
	// The list getent prints lacks the accounts whose primary group this is, so each account is asked.
	// The name of a group may have a space, so each ends with a NUL.
	for _, user := range in.User {
		stdout, stderr, exit, err := check.Run(ctx, "id -nGz -- "+shellquote.ShellQuote(string(user)))
		if err != nil {
			return spec.CheckOutput{}, err
		}
		// id exits non-zero for an account it cannot find or a call it cannot answer; that is no membership answer.
		if exit != 0 {
			return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: user %s: id exit status %d: %s", in.Name, user, exit, strings.TrimSpace(stdout+stderr))
		}
		if groups := strings.Split(stdout, "\x00"); !slices.Contains(groups, string(in.Name)) {
			return kit.Failf("%s: user: %s is not in it: %s", seen, user, strings.TrimSpace(strings.Join(groups, " "))), nil
		}
	}
	return kit.Observe(seen), nil
}
