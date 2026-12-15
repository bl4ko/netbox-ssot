package logger

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

const (
	DEBUG int = iota
	INFO
	WARNING
	ERROR
)

const (
	logCallDepth = 2
	logFilePerm  = 0o600
)

type Logger struct {
	*log.Logger
	level int
}

func New(dest string, logLevel int) (*Logger, error) {
	var output io.Writer
	if dest == "" {
		output = os.Stdout
	} else {
		file, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, logFilePerm)
		if err != nil {
			return nil, err
		}
		output = file
	}
	return &Logger{log.New(output, "", log.LstdFlags), logLevel}, nil
}

func (l *Logger) Output(calldepth int, s string) error {
	_, file, line, ok := runtime.Caller(calldepth)
	if !ok {
		file = "???"
		line = 0
	} else {
		file = filepath.Base(file)
	}

	filePrefix := fmt.Sprintf("%-20s", fmt.Sprintf("%s:%d", file, line))
	if l.level > DEBUG {
		filePrefix = ""
	}

	logMessage := fmt.Sprintf("%s%s", filePrefix, s)

	l.Println(logMessage)
	return nil
}

func (l *Logger) Debug(ctx context.Context, v ...interface{}) error {
	if l.level <= DEBUG {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"DEBUG",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprint(v...),
			),
		)
	}
	return nil
}

func (l *Logger) Debugf(ctx context.Context, format string, v ...interface{}) error {
	if l.level <= DEBUG {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"DEBUG",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprintf(format, v...),
			),
		)
	}
	return nil
}

func (l *Logger) Info(ctx context.Context, v ...interface{}) error {
	if l.level <= INFO {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"INFO",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprint(v...),
			),
		)
	}
	return nil
}

func (l *Logger) Infof(ctx context.Context, format string, v ...interface{}) error {
	if l.level <= INFO {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"INFO",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprintf(format, v...),
			),
		)
	}
	return nil
}

func (l *Logger) Warning(ctx context.Context, v ...interface{}) error {
	if l.level <= WARNING {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"WARNING",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprint(v...),
			),
		)
	}
	return nil
}

func (l *Logger) Warningf(ctx context.Context, format string, v ...interface{}) error {
	if l.level <= WARNING {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"WARNING",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprintf(format, v...),
			),
		)
	}
	return nil
}

func (l *Logger) Error(ctx context.Context, v ...interface{}) error {
	if l.level <= ERROR {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"ERROR",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprint(v...),
			),
		)
	}
	return nil
}

func (l *Logger) Errorf(ctx context.Context, format string, v ...interface{}) error {
	if l.level <= ERROR {
		return l.Output(
			logCallDepth,
			fmt.Sprintf(
				"%-7s (%s): %s",
				"ERROR",
				ctx.Value(constants.CtxSourceKey),
				fmt.Sprintf(format, v...),
			),
		)
	}
	return nil
}
