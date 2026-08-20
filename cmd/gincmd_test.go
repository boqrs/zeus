package cmd

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	log2 "codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/log"
	"github.com/spf13/pflag"
)

var healthHttpClient = http.Client{Timeout: 3 * time.Second}

func TestNewGinCommand(t *testing.T) {
	defer func() {
		_ = recover()
	}()
	log2.Setup(log2.SetProjectName("gin_cmd"), log2.WithWriter(os.Stdout), log2.WithOnFatal(&log2.MockCheckWriteHook{}))
	gcmd := NewGinCommand()
	gcmd.RegFlagSet(&pflag.FlagSet{})
	gcmd.Flags()
	gcmd.GetCmd()
	gcmd.RegShutdownFunc(StopStep{
		StepName: "stopgccm",
		StopFn: func() {
			fmt.Printf("this is stop gin")
		},
	})
	stopfn := gcmd.GetShutdownFunc()
	go func() {
		gcmd.registerHealth()
		gcmd.startServer()
		time.Sleep(time.Second * 10)
	}()
	time.Sleep(time.Second * 3)
	setHttpHealthyStatOpen(healthLivenessPath)
	if err := checkHttpHealthyStat(healthLivenessPath); err != nil {
		t.Errorf("want error nil get error %v", err)
		return
	}
	setHttpHealthyStatClose(healthLivenessPath)
	if err := checkHttpHealthyStat(healthLivenessPath); err == nil {
		t.Errorf("want error not nil")
		return
	}
	time.Sleep(time.Second * 8)
	stopfn()
}

func checkHttpHealthyStat(checkType string) error {
	url := "http://127.0.0.1" + defaultWebServerAddr + healthGroupPath + "/" + checkType
	res, err := healthHttpClient.Get(url)
	if err != nil || res == nil {
		return fmt.Errorf("health check url %v, error %v", url, err)
	}
	if res == nil {
		return fmt.Errorf("health check url %v res nil", url)
	}
	if res.StatusCode >= 400 {
		return fmt.Errorf("health check url %v, res statusCode %v", url, res.StatusCode)
	}
	return nil
}

func setHttpHealthyStatOpen(checkType string) error {
	url := "http://127.0.0.1" + defaultWebServerAddr + healthGroupPath + "/" + checkType + "/open"
	res, err := healthHttpClient.Post(url, "application/json", nil)
	if err != nil || res == nil {
		return fmt.Errorf("health check url %v, error %v", url, err)
	}
	if res == nil {
		return fmt.Errorf("health check url %v res nil", url)
	}
	if res.StatusCode >= 400 {
		return fmt.Errorf("health check url %v, res statusCode %v", url, res.StatusCode)
	}
	return nil
}

func setHttpHealthyStatClose(checkType string) error {
	url := "http://127.0.0.1" + defaultWebServerAddr + healthGroupPath + "/" + checkType + "/close"
	res, err := healthHttpClient.Post(url, "application/json", nil)
	if err != nil || res == nil {
		return fmt.Errorf("health check url %v, error %v", url, err)
	}
	if res == nil {
		return fmt.Errorf("health check url %v res nil", url)
	}
	if res.StatusCode >= 400 {
		return fmt.Errorf("health check url %v, res statusCode %v", url, res.StatusCode)
	}
	return nil
}
