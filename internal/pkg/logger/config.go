// Package logger настраивает журналирование приложения.
package logger

import (
	"errors"
	"fmt"
)

const (
	logOutStdout = "stdout"
	logOutStdin  = "stdin"
	logOutStderr = "stderr"
	logOutFile   = "file"
)

const (
	debug string = "debug"
	prod  string = "prod"
	test  string = "test"
)

const (
	fieldTime   = "time"
	fieldLevel  = "level"
	fieldMSG    = "msg"
	fieldSource = "source"
)

type LogConfig struct {
	Level   string   `comment:"Профиль логирования (debug - уровень DEBUG|prod - Уровень INFO|test - Уровень DEBUG + add source)"                                        env:"LOG_LEVEL"   env-default:"prod"   yaml:"level"`
	File    string   `comment:"Путь к файлу куда писать логи(работает только если в output есть file)"                                                                   env:"LOG_FILE"    yaml:"file"`
	Output  []string `comment:"Вывод логов: (stdout|stdin|stderr|file) поддерживает несколько"                                                                           env:"LOG_OUTPUT"  env-default:"stdout" yaml:"output"`
	Format  string   `comment:"Формат в котором пишутся логи: (json|text)"                                                                                               env:"LOG_FORMAT"  env-default:"text"   yaml:"format"`
	Exclude []string `comment:"Список стандартных полей для исключения (time, level, msg, source)"                                                                       env:"LOG_EXCLUDE" yaml:"exclude"`
}

func (l *LogConfig) Default() {
	if l.Level == "" {
		l.Level = debug
	}

	if l.Format == "" {
		l.Format = "text"
	}

	if len(l.Output) == 0 {
		l.Output = append(l.Output, logOutStdout)
	}
}

func (l *LogConfig) Validate() error {
	levelErr := validateLevel(l.Level)

	formatErr := validateFormat(l.Format)

	var outErr error

	for _, o := range l.Output {
		valid := validateOut(o)
		if !valid {
			outErr = errors.Join(
				outErr,
				fmt.Errorf("invalid log format: %s", o),
			)
		}
	}

	for _, o := range l.Exclude {
		err := validateExcluded(o)
		if err != nil {
			outErr = errors.Join(outErr, err)
		}
	}

	if outErr != nil {
		outErr = fmt.Errorf(
			"%w available out:(file, stdout, stdin, stderr)",
			outErr,
		)
	}

	return errors.Join(levelErr, formatErr, outErr)
}

func validateOut(out string) bool {
	switch out {
	case logOutFile, logOutStderr, logOutStdin, logOutStdout:
		return true
	default:
		return false
	}
}

func validateFormat(format string) error {
	switch format {
	case "json", "text":
		return nil
	default:
		return fmt.Errorf(
			"invalid log format: %s, available formats:(json, text)",
			format,
		)
	}
}

func validateLevel(level string) error {
	switch level {
	case prod, debug, test:
		return nil
	default:
		return fmt.Errorf(
			"invalid log level: %s, available formats:(debug, test, prod)",
			level,
		)
	}
}

func validateExcluded(field string) error {
	switch field {
	case fieldTime, fieldSource, fieldLevel, fieldMSG:
		return nil
	default:
		return fmt.Errorf(
			"invalid excluded field: %s, available fields:(time, level, msg, source)",
			field,
		)
	}
}
