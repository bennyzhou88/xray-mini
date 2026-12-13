package router

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/features/routing"
)

// scriptEngine is a stub: Lua scripts are not included in this minimal build.
type scriptEngine struct{}

var errNoScript = errors.New("routing script is not included in this minimal build")

func newScriptEngine(string) (*scriptEngine, error) { return nil, errNoScript }

func (*scriptEngine) start(*Router) error { return errNoScript }

func (*scriptEngine) close() {}

func (*scriptEngine) pickRoute(routing.Context) (routing.Route, error) { return nil, errNoScript }
