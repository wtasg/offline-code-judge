package executor

import "offline-code-judge/model"

type Executor interface {
	Execute(lang, code, stdin string, limits model.Limits) (*model.ExecResult, error)
}
