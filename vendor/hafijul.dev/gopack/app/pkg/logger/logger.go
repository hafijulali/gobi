package logger

import (
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
	"hafijul.dev/gopack/app/core/constants"
)

var (
	Logger  zerolog.Logger
	LogFile io.WriteCloser
	once    sync.Once
)

type dynamicLevelWriter struct {
	writer io.Writer
}

func (dlw dynamicLevelWriter) Write(p []byte) (n int, err error) {
	return dlw.writer.Write(p)
}

func (dlw dynamicLevelWriter) WriteLevel(level zerolog.Level, p []byte) (n int, err error) {
	if level >= zerolog.GlobalLevel() {
		return dlw.writer.Write(p)
	}
	return len(p), nil
}

func Setup() {
	once.Do(func() {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)

		logFilePath := filepath.Join(constants.LogDirName, constants.LogFileName)
		if err := os.MkdirAll(constants.LogDirName, os.ModePerm); err != nil {
			Errorf("failed to create log directory: %v", err)
		}

		LogFile = &lumberjack.Logger{
			Filename:   logFilePath,
			MaxSize:    constants.LogMaxSize,
			MaxBackups: constants.LogMaxBackups,
			MaxAge:     constants.LogMaxAge,
			Compress:   constants.CompressLog,
		}

		multi := dynamicLevelWriter{
			writer: io.MultiWriter(LogFile, os.Stdout),
		}

		Logger = zerolog.New(multi).
			With().
			Timestamp().
			Int("pid", os.Getpid()).
			CallerWithSkipFrameCount(constants.LoggerSkipFrameCount).
			Logger()
	})
}

func NewFileLogger() {
	once.Do(func() {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)

		logFilePath := filepath.Join(constants.LogDirName, constants.LogFileName)

		LogFile = &lumberjack.Logger{
			Filename:   logFilePath,
			MaxSize:    constants.LogMaxSize,
			MaxBackups: constants.LogMaxBackups,
			MaxAge:     constants.LogMaxAge,
			Compress:   constants.CompressLog,
		}

		Logger = zerolog.New(LogFile).
			With().
			Timestamp().
			Int("pid", os.Getpid()).
			CallerWithSkipFrameCount(constants.LoggerSkipFrameCount).
			Logger()
	})
}

func NewConsoleLogger() {
	once.Do(func() {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
		Logger = zerolog.New(os.Stdout).
			With().
			Timestamp().
			Int("pid", os.Getpid()).
			CallerWithSkipFrameCount(constants.LoggerSkipFrameCount).
			Logger()
	})
}

func SetLogLevel(level string) error {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		Warnf("invalid log level '%s', using default 'info'", level)
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)
	Infof("log level set to %s", lvl.String())
	return nil
}

func Debugf(format string, v ...any) {
	Logger.Debug().Msgf(format, v...)
}

func Infof(format string, v ...any) {
	Logger.Info().Msgf(format, v...)
}

func Warnf(format string, v ...any) {
	Logger.Warn().Msgf(format, v...)
}

func Errorf(format string, v ...any) {
	Logger.Error().Msgf(format, v...)
}

func Fatalf(format string, v ...any) {
	Logger.Fatal().Msgf(format, v...)
}
