package logger

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/rs/zerolog"
)

var Log zerolog.Logger

type CallerHook struct{}

func (h CallerHook) Run(e *zerolog.Event, level zerolog.Level, msg string) {
	pc, file, line, ok := runtime.Caller(6)
	if !ok {
		return
	}

	file = filepath.ToSlash(file)
	funcName := filepath.Base(runtime.FuncForPC(pc).Name())

	e.
		Str("file", file).
		Int("line", line).
		Str("func", funcName)
}

func Init(serviceName string) {
	logDir := os.Getenv("LOG_DIR")
	if logDir == "" {
		logDir = "logs"
	}

	logFile := filepath.Join(logDir, time.Now().Format("2006-01-02")+".log")

	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		NoColor:    false,
		TimeFormat: "2006-01-02 15:04:05",
	}

	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"

	if err := os.MkdirAll(filepath.Dir(logFile), 0755); err != nil {
		Log = zerolog.New(consoleWriter).
			Hook(CallerHook{}).
			With().
			Timestamp().
			Str("service", serviceName).
			Logger()

		Log.Warn().Err(err).Msg("logger: cannot create log directory; file logging disabled")
		setLevel()
		return
	}

	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		Log = zerolog.New(consoleWriter).
			Hook(CallerHook{}).
			With().
			Timestamp().
			Str("service", serviceName).
			Logger()

		Log.Warn().Err(err).Msg("logger: cannot open log file; file logging disabled")
		setLevel()
		return
	}

	multi := io.MultiWriter(consoleWriter, f)

	Log = zerolog.New(multi).
		Hook(CallerHook{}).
		With().
		Timestamp().
		Str("service", serviceName).
		Logger()

	setLevel()
}

func setLevel() {
	if lvl := os.Getenv("LOG_LEVEL"); lvl != "" {
		if level, err := zerolog.ParseLevel(lvl); err == nil {
			zerolog.SetGlobalLevel(level)
			return
		}
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		return
	}
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
}

func Info(msg string)  { Log.Info().Msg(msg) }
func Debug(msg string) { Log.Debug().Msg(msg) }
func Warn(msg string)  { Log.Warn().Msg(msg) }
func Fatal(msg string) { Log.Fatal().Msg(msg) }

func Error(err error) {
	Log.Error().Err(err).Msg("")
}

func ErrorMsg(msg string, err error) {
	Log.Error().Err(err).Msg(msg)
}

type Field struct {
	Key string
	Val interface{}
}

func FieldF(k string, v interface{}) Field { return Field{k, v} }

func logWithFields(level zerolog.Level, msg string, fields ...Field) {
	e := Log.WithLevel(level)
	for _, f := range fields {
		e = e.Interface(f.Key, f.Val)
	}
	e.Msg(msg)
}

func InfoF(msg string, fields ...Field)  { logWithFields(zerolog.InfoLevel, msg, fields...) }
func DebugF(msg string, fields ...Field) { logWithFields(zerolog.DebugLevel, msg, fields...) }
func WarnF(msg string, fields ...Field)  { logWithFields(zerolog.WarnLevel, msg, fields...) }
