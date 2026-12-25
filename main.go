package main

func main() {
	cfg := &config{
		commands:      getCommands(),
		caughtPokemon: make(map[string]Pokemon),
	}
	startRepl(cfg)
}
