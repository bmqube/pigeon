package commands

type Registry struct {
	commands map[string]Command
}

func NewRegistry() *Registry {
	cr := &Registry{
		commands: make(map[string]Command),
	}
	cr.registerCommands("PING", &PingCommand{})
	cr.registerCommands("CONNECT", &ConnectCommand{})

	return cr
}

func (cr *Registry) registerCommands(name string, command Command) {
	cr.commands[name] = command
}

func (cr *Registry) Get(name string) Command {
	return cr.commands[name]
}
