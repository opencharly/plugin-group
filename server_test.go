package group

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
)

type check = map[string]any

// programs puts shell scripts in front of the venue's own programs.
func programs(t *testing.T, scripts map[string]string) {
	t.Helper()
	bin := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}

func ask(t *testing.T, plugin pb.CharlyClient, name string, with check) (said string, passed bool, failed string) {
	t.Helper()
	input := check{"name": name, "present": true}
	for k, v := range with {
		input[k] = v
	}
	seen, failed := plugintest.Check(t.Context(), t, plugin, "group", input, check{"run_as": "daemon"})
	return seen.Stdout + seen.Stderr, seen.ExitStatus == 0, failed
}

type trial struct {
	name string
	with check
	want string // "" passes, and any other text is what the failed check says
}

func run(t *testing.T, trials []trial) {
	t.Helper()
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	for _, c := range trials {
		said, passed, failed := ask(t, plugin, c.name, c.with)
		if strings.HasPrefix(c.want, "unavailable: ") {
			if !strings.HasPrefix(failed, c.want) {
				t.Errorf("%s %v: %q, error %q; want error %q", c.name, c.with, said, failed, c.want)
			}
		} else if failed != "" || passed != (c.want == "") || !strings.Contains(said, c.want) {
			t.Errorf("%s %v: %q, error %q; want %q", c.name, c.with, said, failed, c.want)
		}
		for _, asked := range venue.Asked() {
			if asked.Run_as != "daemon" || asked.Identity != "" {
				t.Errorf("the venue was asked for %+v, want a command as daemon in the check's own venue", asked)
			}
		}
	}
}

func TestThePluginSeesTheGroupsOfTheVenue(t *testing.T) {
	run(t, []trial{
		{"root", check{"user": []string{"root"}}, ""}, // it is root's primary group
		{"root", check{"present": false}, "the group root has gid 0"},
		{"root", check{"gid": 0}, ""},
		{"root", check{"gid": 1}, "gid: expected 1"},
		{"0", check{}, "there is no group 0"}, // it is root's number
		{"--help", check{"present": false}, ""},
		{"root", check{"user": []string{"root", "nobody"}}, "user: nobody is not in it"},
		{"root", check{"user": []string{"charly-absent"}}, "unavailable: root: user charly-absent: id exit status "},
		{"charly-absent", check{}, "there is no group charly-absent"},
		{"charly-absent", check{"present": false}, ""},
		{"charly-absent; echo a:x:1:", check{"present": false}, ""}, // a name is never a command
		{"root", check{"user": []string{"nobody; echo root"}}, "unavailable: root: user nobody; echo root: id exit status "},
	})
}

func TestTheNumberIsCompared(t *testing.T) {
	programs(t, map[string]string{"getent": "echo render:x:105:app", "id": `printf 'app\0renderer\0domain users\0'`})
	run(t, []trial{
		{"render", check{"gid": 105}, ""},
		{"render", check{"gid": 10}, "gid: expected 10"},
		{"render", check{"user": []string{"app"}}, "user: app is not in it"}, // renderer is another group
		{"render", check{"gid": 0}, "gid: expected 0"},
	})
}

func TestTheNameOfAGroupMayHaveASpace(t *testing.T) {
	programs(t, map[string]string{"getent": `echo "$3:x:105:"`, "id": `printf 'app\0domain users\0'`})
	run(t, []trial{
		{"domain users", check{"user": []string{"app"}}, ""},
		{"domain", check{"user": []string{"app"}}, "user: app is not in it"},
	})
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	absent := check{"present": false}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	for field, value := range (check{"gid": 0, "user": []string{"a"}}) {
		if said, _, failed := ask(t, plugin, "root", check{"present": false, field: value}); !strings.HasPrefix(failed, "invalid: ") {
			t.Errorf("no group, with %s: %q, error %q", field, said, failed)
		}
	}
	closed := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	if said, _, failed := ask(t, closed, "a", absent); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: %q, error %q", said, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, closed, "port", check{"name": "a"}, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
	for _, getent := range []string{"exit 127", "echo no database; exit 2", "echo a:x:1:; exit 1", "echo nonsense"} {
		programs(t, map[string]string{"getent": getent})
		if said, _, failed := ask(t, plugin, "a", absent); !strings.HasPrefix(failed, "unavailable: a: ") {
			t.Errorf("%s: %q, error %q", getent, said, failed)
		}
	}
	for why, id := range map[string]string{"no id": "exit 127", "no such account": "echo \"id: 'app': no such user\" >&2; exit 1", "nss failure": "exit 4"} {
		programs(t, map[string]string{"getent": "echo render:x:105:", "id": id})
		if said, _, failed := ask(t, plugin, "render", check{"user": []string{"app"}}); !strings.HasPrefix(failed, "unavailable: render: user app: id exit status ") {
			t.Errorf("%s: %q, error %q", why, said, failed)
		}
	}
}
