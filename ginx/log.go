package ginx

import (
	log2 "codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/log"
)

var (
	defaultLogFields = map[string]interface{}{"pkg": "gin", "type": "internal"}
	log              = initLog()
)

func initLog() log2.Logger {
	os := []log2.Option{ // 根据实际需求添加option
		log2.WithLevelEnabler(log2.DebugLevel),
		log2.WithEncoderCfg(log2.NewEncoderConfig()),
		log2.AddCallerSkip(1),
		log2.AddCaller(),
	}
	l, _ := log2.New(log2.ZapLogger, os...)
	return l.WithFields(defaultLogFields)
}

func SetLog(l log2.Logger) {
	log = l.WithFields(defaultLogFields)
	log.Debug("gin log is set")
}

type panicWrite struct {
}

func (pw *panicWrite) Write(p []byte) (n int, err error) {
	log.Errorf("zeus gin panic: %v", string(p))
	return len(p), nil
}

type errorWrite struct {
}

func (ew *errorWrite) Write(p []byte) (n int, err error) {
	log.Errorf("zeus gin error: %v", string(p))
	return len(p), nil
}

type normalWrite struct {
}

func (nw *normalWrite) Write(p []byte) (n int, err error) {
	log.Infof("zeus gin: %v", string(p))
	return len(p), nil
}
