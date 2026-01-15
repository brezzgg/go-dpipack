package main

import (
	"github.com/brezzgg/go-dpipack/cmd"
	"github.com/brezzgg/go-packages/lg"
)

func main() {
	defer lg.Close()

	cmd.Execute()

	// defer lg.Close()
	//
	// var confName string
	// flag.StringVar(&confName, "c", "config.conf", "Config file")
	// flag.Parse()
	//
	// exeName, err := os.Executable()
	// if err != nil {
	// 	lg.Warn("failed to get executable path", err)
	// }
	//
	// f, err := os.Open(filepath.Join(filepath.Dir(exeName), confName))
	// if err != nil {
	// 	lg.Fatal("failed to open file", err)
	// }
	// cfg := config.Config{}
	// if err := cfg.Parse(bufio.NewScanner(f)); err != nil {
	// 	lg.Fatal("failed to parse config", err)
	// }
	// for _, r := range cfg.Regions {
	// 	lg.Info("region", lg.C{"name": r.Name, "lines_n": len(r.Lines)})
	// }
	// for k, v := range cfg.Vars {
	// 	lg.Info("var", lg.C{"name": k, "value": v})
	// }
	// lg.Info("requested", lg.C{"req": cfg.GetRequestedVars()})
	// for _, r := range cfg.Regions {
	// 	res, err := r.Compile(cfg.Vars)
	// 	if err != nil {
	// 		lg.Warn("failed to compile", err)
	// 	} else {
	// 		lg.Info("regiong compiled", lg.C{"res": res})
	// 	}
	// }
}
