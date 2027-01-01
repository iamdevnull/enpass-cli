package main

import "github.com/sirupsen/logrus"

var writeCommands = map[string]bool{
	cmdCreate: true, cmdEdit: true, cmdTrash: true, cmdRestore: true, cmdDelete: true,
}

// refuseWhileAppRuns stops a write the running app could overwrite.
func refuseWhileAppRuns(logger *logrus.Logger, args *Args) {
	if !writeCommands[args.command] || *args.allowRunningApp {
		return
	}
	running, err := appRunning()
	if err != nil {
		logger.WithError(err).Fatal("write refused: could not check whether Enpass runs (-allowRunningApp skips this)")
	}
	if running {
		logger.Fatal("write refused: close Enpass first (-allowRunningApp writes anyway)")
	}
}
