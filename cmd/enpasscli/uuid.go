package main

import "github.com/pkg/errors"

var uuidCommands = map[string]bool{
	cmdShow: true, cmdEdit: true, cmdTrash: true, cmdRestore: true,
}

// selectByUUID refuses every use of -uuid that could reach another entry than
// the named one: an empty value, a command that ignores it, or filters beside it.
func (args *Args) selectByUUID(passed, typePassed bool) error {
	if !passed {
		return nil
	}
	if *args.uuid == "" {
		return errors.New("-uuid needs a value")
	}
	if !uuidCommands[args.command] {
		return errors.New("-uuid selects only for show, edit, trash and restore")
	}
	if len(args.filters) > 0 {
		return errors.New("-uuid takes no filter beside it (flags go before the command)")
	}
	// The default type would hide an entry without a password field
	if !typePassed {
		*args.cardType = ""
	}
	return nil
}
