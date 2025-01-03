package rt

import (
	"log/slog"
	"os"
)

var Boq Runtime

type StopReason string

const (
	SRUnknown          StopReason = "sru"
	SRFin                         = "srf"
	SRYield                       = "sry"
	SRAssertionFailure            = "sraf"
	SRErr                         = "sre"
)

type Inspectable interface {
	Inspect() string
}

type Runtime interface {
	Start() error
	Yield(Inspectable)
	Stop(StopReason, int64)
}

var _ Runtime = &defaultRt{}

type defaultRt struct {
	persistAt string
}

func (rt *defaultRt) Start() error {
	return nil
}

func (rt *defaultRt) Stop(sr StopReason, code int64) {
	slog.Debug("runtime stop", "sr", string(sr), "c", code)
	os.RemoveAll(rt.persistAt)
	os.Exit(int(code))
}

func (rt *defaultRt) Yield(val Inspectable) {
	println(val.Inspect())
	rt.Stop(SRYield, 0)
}
