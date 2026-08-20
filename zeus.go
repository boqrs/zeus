package zeus

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/cmd"
	log2 "codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/log"
	"codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/pprof"
	"codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/step"
	"github.com/spf13/cobra"
)

type Service interface {
	RouterRegister()
}

type Zeus struct {
	cmd                *cobra.Command
	persistentPreRunE  *step.Steps
	persistentPostRunE *step.Steps
}

func NewZeus() *Zeus {
	d := &Zeus{
		cmd:                &cobra.Command{Use: "root", Short: "just for root"},
		persistentPreRunE:  step.New(),
		persistentPostRunE: step.New(),
	}
	return d
}

// ZeusStart be care cmds should not use PersistentXXXRunX，this is use by Zeus root cmd
//
//	lifecycle:
//				PersistentPreRun
//				PreRun
//				Run
//				PostRun
//				PersistentPostRun
func (d *Zeus) ZeusStart(projectName string, cmds ...cmd.Commander) error {
	if projectName == "" {
		return fmt.Errorf("projectName can not be nil")
	}

	// global pre run function
	d.cmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		d.persistentPreRunE.RegSysFirstSteps(step.InstanceStep{
			StepName: "logger", Func: func() error {
				log2.Setup(log2.SetProjectName(projectName), log2.WithWriter(os.Stdout))
				return nil
			},
		})
		d.persistentPreRunE.RegSysSecondSteps(step.InstanceStep{
			StepName: "conf", Func: func() error {
				return nil
			}})
		d.persistentPreRunE.RegSysThirdSteps(step.InstanceStep{
			StepName: "tracing", Func: func() error {
				return nil
			}})
		d.persistentPreRunE.RegSysFourthSteps(step.InstanceStep{
			StepName: "pprof", Func: func() error {
				pprof.Setup()
				return nil
			}})
		return d.persistentPreRunE.Run()
	}

	// global post run function
	d.cmd.PersistentPostRunE = func(cmd *cobra.Command, args []string) error {
		d.persistentPostRunE.RegSysFirstSteps(step.InstanceStep{
			StepName: "tracing", Func: func() error {
				return nil
			}})
		d.persistentPostRunE.RegSysSecondSteps(step.InstanceStep{
			StepName: "metric", Func: func() error {
				return nil
			}})
		return d.persistentPostRunE.Run()
	}

	// append other cmds
	for _, c := range cmds {
		originCmd := c.GetCmd()
		if originCmd == nil {
			return fmt.Errorf("cmd can not be nil")
		}
		originCmd.RunE = wrapCobrCmdRun(originCmd.RunE, c.GetShutdownFunc())
		d.cmd.AddCommand(originCmd)
	}

	return d.cmd.Execute()
}

// Deprecated:: Use ZeusStart
var defaultZeus = NewZeus()

// Deprecated:: Use ZeusStart
func Start(project string, cmds ...cmd.Commander) {
	if err := defaultZeus.ZeusStart(project, cmds...); err != nil {
		panic(err)
	}
}

type CobraRun func(cmd *cobra.Command, args []string) error

func wrapCobrCmdRun(cobraRun CobraRun, shutdownFunc func()) CobraRun {
	finishChan := make(chan struct{})
	quit := make(chan os.Signal, 1)
	return func(cmd *cobra.Command, args []string) error {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log2.Infof("[error] Panic occurred in start process: %#v\n", r)
				}
				finishChan <- struct{}{}
			}()
			err := cobraRun(cmd, args)
			if err != nil {
				log2.Infof("cobra cmd rune error %v\n", err)
			}
		}()
		waitingForNotifies(quit, finishChan, shutdownFunc)
		return nil
	}
}

func waitingForNotifies(quit chan os.Signal, finishChan <-chan struct{}, shutdownFunc func()) {
	signal.Ignore(syscall.SIGHUP)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer func() {
		if r := recover(); r != nil {
			log2.Infof("[error] Panic occurred in shutdown process: %s\n", r)
			os.Exit(3)
		}
	}()

	select {
	case <-quit:
		log2.Info("[info] Shuting down ...\n")
		if shutdownFunc == nil {
			log2.Info("shutdownFunc is nil")
		} else {
			shutdownFunc()
		}
	case <-finishChan:
		log2.Info("[Zeus] Finish.\n")
	}

	log2.Info("[Zeus] Exited.\n")
}
