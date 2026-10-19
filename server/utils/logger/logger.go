package logger

import (
	"context"

	"github.com/koomx/feking/server/global"
	"go.uber.org/zap"
)

type Entry struct {
	fields []zap.Field
}

func Bg() *Entry { return &Entry{} }

func WithCtx(context.Context) *Entry { return &Entry{} }

func FromCtx(context.Context) *Entry { return &Entry{} }

func (e *Entry) Mod(name string) *Entry {
	return e.Field("mod", name)
}

func (e *Entry) Err(err error) *Entry {
	if err != nil {
		return e.Field("error", err.Error())
	}
	return e
}

func (e *Entry) Field(key string, value any) *Entry {
	e.fields = append(e.fields, zap.Any(key, value))
	return e
}

func (e *Entry) Error(message string) {
	global.GVA_LOG.Error(message, e.fields...)
}

func (e *Entry) Warn(message string) {
	global.GVA_LOG.Warn(message, e.fields...)
}

func (e *Entry) Info(message string) {
	global.GVA_LOG.Info(message, e.fields...)
}

func (e *Entry) GetTraceID() string { return "" }
