// Package cmd provide cli rules
package cmd

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/brezzgg/go-dpipack/internal/config"
	"github.com/brezzgg/go-packages/lg"
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{Use: "pack"}

	testCmd = &cobra.Command{
		Use:   "test",
		Short: "Test configuration",
		Run: func(cmd *cobra.Command, args []string) {
			lg.Info("reading config", lg.C{"file": filepath.Base(confName)})
			var errs []error

			for _, reg := range conf.Regions {
				var (
					res      lg.C
					logLevel lg.LogLevel
				)
				if _, err := reg.Compile(conf.Vars); err != nil {
					res = lg.C{"compile_ok": false}
					logLevel = lg.LogLevelWarn
					errs = append(errs, err)
				} else {
					res = lg.C{"compile_ok": true}
					logLevel = lg.LogLevelInfo
				}
				if req, ok := reg.GetRequiredVars(); ok {
					res["vars"] = strings.Join(req, ",")
				}
				lg.Log(logLevel, "region", lg.C{"name": reg.Name, "line_count": len(reg.Lines)}, res)
			}

			for name, val := range conf.Vars {
				lg.Info("var", lg.C{"name": name, "value": val})
			}

			if req := conf.GetRequiredVars(); req != nil {
				lg.Info("required vars", lg.C{"vars": strings.Join(req, ",")})
			}

			if len(errs) == 0 {
				lg.Info("config ok")
			} else {
				lg.Error("bad config", lg.C{"error_count": len(errs)})
				for _, err := range errs {
					lg.Error(err.Error())
				}
			}
		},
	}

	varsCmd = &cobra.Command{
		Use:   "vars",
		Short: "List existed vars",
		Run: func(cmd *cobra.Command, args []string) {
			for name, value := range conf.Vars {
				lg.Info(lg.F("%s: '%s'", name, value))
			}
		},
	}

	varCmd = &cobra.Command{
		Use:   "var",
		Short: "Show var value",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			for name, value := range conf.Vars {
				if strings.EqualFold(name, args[0]) {
					lg.Info(lg.F("%s: '%s'", name, value))
				}
			}
		},
	}

	configCmd = &cobra.Command{
		Use:     "config",
		Aliases: []string{"conf", "cfg"},
		Short:   "Manage config read/edit/compile",
	}

	confName string
)

var conf *config.Config

func Execute() {
	configurateLogger()
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVarP(
		&confName, "config", "c", "config.conf", "select config file",
	)

	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(testCmd)
	configCmd.AddCommand(varsCmd)
	configCmd.AddCommand(varCmd)

	if err := rootCmd.Execute(); err != nil {
		lg.Fatal("error:", err)
	}
}

func initConfig() {
	var configPath string

	if exe, err := os.Executable(); err != nil {
		configPath = confName
		lg.Warn("failed to get executable path", err)
	} else {
		configPath = filepath.Join(filepath.Dir(exe), confName)
	}

	f, err := os.Open(configPath)
	if err != nil {
		lg.Fatal("failed to read file", err)
	}

	cfg := &config.Config{}
	if err := cfg.Parse(bufio.NewScanner(f)); err != nil {
		lg.Fatal("failed to parse config", err)
	}

	conf = cfg
}

func configurateLogger() {
	lg.GlobalLogger = lg.NewLogger(
		lg.WithConstantLevelOptions(lg.LevelOptionCallerOnlyFile),
		lg.WithSplitFilePrefix(true),
	)
}
