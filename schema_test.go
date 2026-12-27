package group

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesANameAndWhatTheGroupHas(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#GroupCheck": {
		`{"name":"render"}`:                                true,
		`{"name":"render","present":false}`:                true,
		`{"name":"render","gid":105,"user":["app","web"]}`: true,
		`{"name":"render","gid":-1}`:                       false,
		`{"name":"render","gid":"105"}`:                    false,
		`{"name":"render","user":"app"}`:                   false,
		`{"name":"root","gid":0}`:                          true,
		`{"name":"domain users","user":["_apt"]}`:          true,
		`{"name":""}`:                                      false,
		`{"gid":105}`:                                      false,
		`"render"`:                                         false,
		`{"name":"render","phase":"ready"}`:                false,
		`{"group":{"name":"render"}}`:                      false,
	}})
}
