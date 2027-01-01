package harbor

// Extension points are compiled and reviewed with the application. There is
// no dynamic plugin loading, shell command hook or remotely supplied code.
func Registries() map[string]Registry {
	return map[string]Registry{"official": Official{HTTP: publicClient()}}
}
func extraAdapters(home, config string) []Adapter { return nil }
